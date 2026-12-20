#!/usr/bin/env python3
"""Stage 6 SimPO preference trainer for Qwen4-35B-A3B LoRA (single A100, reference-free).

SimPO (Simple Preference Optimization, Meng et al. 2024) requires NO second reference
model in VRAM, making it ideal for a single 80 GB A100 on top of the best Stage 5 SFT LoRA.

Expected JSONL row format (dataset/dpo/pairs.jsonl):
{
  "task_id": "...",
  "tools": [...],
  "chosen_messages": [... full conversation with clean Astra fix ...],
  "rejected_messages": [... full conversation with real student failure ...]
}

Loss:
  L_SimPO = -log sigma( beta * (mean_logp(chosen) - mean_logp(rejected) - gamma) )
            + sft_weight * NLL(chosen)
"""

from __future__ import annotations

import argparse
import json
import logging
import math
import random
import sys
from pathlib import Path
from typing import Any

sys.path.insert(0, str(Path(__file__).resolve().parent))

from masking import IGNORE_INDEX, tokenize_sft_example
from qwen4_loader import load_qwen4_for_lora
from verify_basalt_compat import normalize_adapter

logging.basicConfig(level=logging.INFO, format="%(asctime)s [%(levelname)s] %(message)s")
log = logging.getLogger("train_simpo")


def sequence_avg_logprob(logits: Any, labels: Any) -> Any:
    """Compute length-normalized average log-probability over non-masked assistant tokens."""
    import torch
    import torch.nn.functional as F

    shift_logits = logits[:, :-1, :].float()
    shift_labels = labels[:, 1:]
    mask = shift_labels != IGNORE_INDEX
    safe_labels = shift_labels.clamp(min=0)

    log_probs = F.log_softmax(shift_logits, dim=-1)
    token_lp = torch.gather(log_probs, dim=-1, index=safe_labels.unsqueeze(-1)).squeeze(-1)
    token_lp = token_lp * mask.float()
    denom = mask.float().sum(dim=-1).clamp(min=1.0)
    return token_lp.sum(dim=-1) / denom


def main() -> int:
    ap = argparse.ArgumentParser(description="Stage 6 SimPO trainer on top of an SFT LoRA checkpoint")
    ap.add_argument("--config", type=Path, required=True, help="train/configs/simpo_v1.json")
    ap.add_argument("--sft-adapter", type=Path, required=True, help="Starting Stage 5 SFT PEFT adapter directory")
    ap.add_argument("--data", type=Path, required=True, help="Contrastive pairs JSONL (dataset/dpo/pairs.jsonl)")
    ap.add_argument("--output", type=Path, default=Path("outputs/simpo_v1"))
    ap.add_argument("--mask-empty-think", action="store_true")
    ap.add_argument("--reasoning-effort", choices=["xhigh", "high", "low", "off"], default="high")
    ap.add_argument("--export-dtype", choices=["bf16", "fp16", "fp32"], default="bf16")
    args = ap.parse_args()

    import torch
    import torch.nn.functional as F
    from peft import PeftModel

    cfg = json.loads(args.config.read_text(encoding="utf-8"))
    scfg = cfg["simpo"]

    rows: list[dict[str, Any]] = []
    with args.data.open("r", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    if not rows:
        raise ValueError(f"No preference pairs found in {args.data}")

    model, tokenizer, meta = load_qwen4_for_lora(cfg)
    log.info("Base model loaded: %s", meta)
    model = PeftModel.from_pretrained(model, str(args.sft_adapter), is_trainable=True)
    model.print_trainable_parameters()

    max_len = int(scfg.get("max_seq_len", 12288))
    pairs: list[tuple[dict[str, list[int]], dict[str, list[int]]]] = []
    for row in rows:
        tools = row.get("tools")
        chosen = tokenize_sft_example(
            {"messages": row["chosen_messages"], "tools": tools},
            tokenizer=tokenizer,
            max_seq_len=max_len,
            mask_empty_think=args.mask_empty_think,
            reasoning_effort=args.reasoning_effort,
        )
        rejected = tokenize_sft_example(
            {"messages": row["rejected_messages"], "tools": tools},
            tokenizer=tokenizer,
            max_seq_len=max_len,
            mask_empty_think=args.mask_empty_think,
            reasoning_effort=args.reasoning_effort,
        )
        if any(x != IGNORE_INDEX for x in chosen["labels"]) and any(x != IGNORE_INDEX for x in rejected["labels"]):
            pairs.append((chosen, rejected))

    log.info("Prepared %d valid SimPO preference pairs", len(pairs))
    beta = float(scfg.get("beta", 2.0))
    gamma_ratio = float(scfg.get("gamma_beta_ratio", 0.5))
    sft_weight = float(scfg.get("sft_weight", 0.1))
    grad_accum = int(scfg.get("grad_accum_steps", 16))
    epochs = int(scfg.get("epochs", 1))
    lr = float(scfg.get("learning_rate", 5e-6))

    trainable_params = [p for p in model.parameters() if p.requires_grad]
    optimizer = torch.optim.AdamW(trainable_params, lr=lr, weight_decay=0.01)

    total_opt_steps = max(1, (len(pairs) * epochs + grad_accum - 1) // grad_accum)
    warmup_steps = int(total_opt_steps * float(scfg.get("warmup_ratio", 0.1)))

    def lr_lambda(step: int) -> float:
        if step < warmup_steps:
            return float(step + 1) / float(max(1, warmup_steps))
        progress = float(step - warmup_steps) / float(max(1, total_opt_steps - warmup_steps))
        return max(0.05, 0.5 * (1.0 + math.cos(math.pi * progress)))

    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lr_lambda)
    device = next(p.device for p in trainable_params)

    model.train()
    optimizer.zero_grad()
    global_step = 0
    running_loss = 0.0
    running_margin = 0.0
    micro = 0
    rng = random.Random(int(scfg.get("seed", 42)))

    for ep in range(epochs):
        rng.shuffle(pairs)
        micro = 0
        running_loss = 0.0
        running_margin = 0.0
        for idx, (chosen, rejected) in enumerate(pairs):
            is_last_in_epoch = idx == len(pairs) - 1
            remaining_in_epoch = len(pairs) - (idx - (micro % grad_accum))
            effective_accum = min(grad_accum, remaining_in_epoch)

            c_ids = torch.tensor([chosen["input_ids"]], dtype=torch.long, device=device)
            c_mask = torch.tensor([chosen["attention_mask"]], dtype=torch.long, device=device)
            c_lbl = torch.tensor([chosen["labels"]], dtype=torch.long, device=device)

            r_ids = torch.tensor([rejected["input_ids"]], dtype=torch.long, device=device)
            r_mask = torch.tensor([rejected["attention_mask"]], dtype=torch.long, device=device)
            r_lbl = torch.tensor([rejected["labels"]], dtype=torch.long, device=device)

            with torch.amp.autocast("cuda", dtype=torch.bfloat16):
                c_out = model(input_ids=c_ids, attention_mask=c_mask)
                c_lp = sequence_avg_logprob(c_out.logits, c_lbl)

                r_out = model(input_ids=r_ids, attention_mask=r_mask)
                r_lp = sequence_avg_logprob(r_out.logits, r_lbl)

                margin = c_lp - r_lp
                simpo_loss = -F.logsigmoid(beta * (margin - gamma_ratio)).mean()
                nll_loss = -c_lp.mean()
                loss = (simpo_loss + sft_weight * nll_loss) / effective_accum

            loss.backward()
            running_loss += float(loss.item() * effective_accum)
            running_margin += float(margin.mean().item())
            micro += 1

            if micro % grad_accum == 0 or is_last_in_epoch:
                torch.nn.utils.clip_grad_norm_(trainable_params, float(scfg.get("max_grad_norm", 1.0)))
                optimizer.step()
                scheduler.step()
                optimizer.zero_grad()
                global_step += 1

                if global_step % int(scfg.get("logging_steps", 5)) == 0 or is_last_in_epoch:
                    log.info(
                        "epoch=%d step=%d/%d loss=%.4f margin=%.4f lr=%.2e",
                        ep + 1,
                        global_step,
                        total_opt_steps,
                        running_loss / effective_accum,
                        running_margin / effective_accum,
                        scheduler.get_last_lr()[0],
                    )
                running_loss = 0.0
                running_margin = 0.0

    args.output.mkdir(parents=True, exist_ok=True)
    raw_export = args.output / "adapter_raw"
    basalt_export = args.output / "basalt_ready"
    model.save_pretrained(str(raw_export))
    report = normalize_adapter(raw_export, basalt_export, dtype=args.export_dtype)
    (args.output / "basalt_compat_report.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    log.info("SimPO complete -> %s (ok=%s)", basalt_export, report["ok"])
    return 0 if report["ok"] else 1


if __name__ == "__main__":
    sys.exit(main())
