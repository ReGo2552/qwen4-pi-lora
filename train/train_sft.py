#!/usr/bin/env python3
"""Stage 3/4/5 SFT LoRA trainer for Qwen4-35B-A3B targeting basalt-qwen4-lora.

Features:
- Strict assistant-only loss masking (system, user, and tool outputs masked with -100)
- Optional --mask-empty-think for action-only SFT batches (prevents suppressing native <think>)
- Single-GPU A100 support: CPU-pinned PLE/Engram + 4-bit NF4 QLoRA (or autohalo) + FP32 router
- Optional oversampling of recovery / DAgger samples (--recovery-repeat / --dagger-data)
- Automatic export and verification of basalt-qwen4-lora compatible PEFT safetensors

Examples:
  # Dry-run mask inspection (CPU only, 0 GPU needed)
  python train/train_sft.py --config train/configs/sft_dense_r16.json --data dataset/curated/sft_batch01.jsonl --inspect-sample 0

  # Stage 3 smoke test (30 steps) on A100
  python train/train_sft.py --config train/configs/sft_dense_r8.json --data dataset/curated/sft_batch01.jsonl --output outputs/smoke_r8 --smoke --mask-empty-think

  # Stage 4 full SFT ablation (dense r=16)
  python train/train_sft.py --config train/configs/sft_dense_r16.json --data dataset/curated/sft_v1.jsonl --output outputs/sft_dense_r16 --mask-empty-think
"""

from __future__ import annotations

import argparse
import json
import logging
import os
import random
import sys
from pathlib import Path
from typing import Any

# Allow running directly as `python train/train_sft.py`
sys.path.insert(0, str(Path(__file__).resolve().parent))

from masking import IGNORE_INDEX, summarize_mask, tokenize_sft_example
from qwen4_loader import attach_basalt_lora, load_qwen4_for_lora
from verify_basalt_compat import normalize_adapter

logging.basicConfig(level=logging.INFO, format="%(asctime)s [%(levelname)s] %(message)s")
log = logging.getLogger("train_sft")


def load_jsonl_samples(paths: list[Path], dagger_paths: list[Path], dagger_repeat: int) -> list[dict[str, Any]]:
    samples: list[dict[str, Any]] = []
    for p in paths:
        with p.open("r", encoding="utf-8") as f:
            for line in f:
                line = line.strip()
                if line:
                    samples.append(json.loads(line))
    if dagger_paths:
        dagger_rows: list[dict[str, Any]] = []
        for p in dagger_paths:
            with p.open("r", encoding="utf-8") as f:
                for line in f:
                    line = line.strip()
                    if line:
                        dagger_rows.append(json.loads(line))
        for _ in range(max(1, dagger_repeat)):
            samples.extend(dagger_rows)
        log.info("Added %d DAgger rows x%d -> total %d samples", len(dagger_rows), dagger_repeat, len(samples))
    return samples


class AssistantOnlyDataset:
    def __init__(
        self,
        samples: list[dict[str, Any]],
        tokenizer: Any,
        max_seq_len: int,
        mask_empty_think: bool,
        reasoning_effort: str | None = "high",
    ):
        self.items: list[dict[str, list[int]]] = []
        skipped_empty = 0
        for s in samples:
            ex = tokenize_sft_example(
                s,
                tokenizer=tokenizer,
                max_seq_len=max_seq_len,
                mask_empty_think=mask_empty_think,
                reasoning_effort=reasoning_effort,
            )
            if any(lbl != IGNORE_INDEX for lbl in ex["labels"]):
                self.items.append(ex)
            else:
                skipped_empty += 1
        if skipped_empty:
            log.warning("Skipped %d sample(s) with 0 supervised tokens after truncation.", skipped_empty)

    def __len__(self) -> int:
        return len(self.items)

    def __getitem__(self, idx: int) -> dict[str, list[int]]:
        return self.items[idx]


class PadCollator:
    def __init__(self, pad_token_id: int):
        self.pad_token_id = pad_token_id

    def __call__(self, features: list[dict[str, list[int]]]) -> dict[str, Any]:
        import torch

        max_len = max(len(f["input_ids"]) for f in features)
        # Pad to multiple of 8 for Tensor Core efficiency
        max_len = ((max_len + 7) // 8) * 8
        input_ids, attention_mask, labels = [], [], []
        for f in features:
            pad = max_len - len(f["input_ids"])
            input_ids.append(f["input_ids"] + [self.pad_token_id] * pad)
            attention_mask.append(f["attention_mask"] + [0] * pad)
            labels.append(f["labels"] + [IGNORE_INDEX] * pad)
        return {
            "input_ids": torch.tensor(input_ids, dtype=torch.long),
            "attention_mask": torch.tensor(attention_mask, dtype=torch.long),
            "labels": torch.tensor(labels, dtype=torch.long),
        }


def inspect_sample(
    sample: dict[str, Any],
    cfg: dict[str, Any],
    mask_empty_think: bool,
    reasoning_effort: str | None = "high",
) -> None:
    from transformers import AutoTokenizer

    tok = AutoTokenizer.from_pretrained(cfg["base_model"], trust_remote_code=True)
    ex = tokenize_sft_example(
        sample,
        tokenizer=tok,
        max_seq_len=int(cfg["training"]["max_seq_len"]),
        mask_empty_think=mask_empty_think,
        reasoning_effort=reasoning_effort,
    )
    stats = summarize_mask(ex["input_ids"], ex["labels"])
    print("Mask summary:", json.dumps(stats, indent=2))
    # Print contiguous supervised chunks
    chunks: list[list[int]] = []
    cur: list[int] = []
    for tid, lbl in zip(ex["input_ids"], ex["labels"]):
        if lbl != IGNORE_INDEX:
            cur.append(tid)
        elif cur:
            chunks.append(cur)
            cur = []
    if cur:
        chunks.append(cur)
    print(f"Supervised assistant chunks ({len(chunks)}):")
    for idx, ch in enumerate(chunks):
        text = tok.decode(ch, skip_special_tokens=False)
        print(f"--- chunk {idx} ({len(ch)} tokens) ---")
        print(text[:500] + ("..." if len(text) > 500 else ""))


def main() -> int:
    ap = argparse.ArgumentParser(description="Train Qwen4-35B-A3B SFT LoRA for pi + basalt-qwen4-lora")
    ap.add_argument("--config", type=Path, required=True, help="JSON config under train/configs/")
    ap.add_argument("--data", type=Path, nargs="+", required=True, help="Curated SFT JSONL file(s)")
    ap.add_argument("--dagger-data", type=Path, nargs="*", default=[], help="Optional Stage 5 DAgger JSONL file(s)")
    ap.add_argument("--dagger-repeat", type=int, default=2, help="Oversampling multiplier for DAgger data")
    ap.add_argument("--output", type=Path, default=Path("outputs/sft_run"), help="Checkpoint & export output dir")
    ap.add_argument("--smoke", action="store_true", help="Run 30-step Stage 3 smoke test and export immediately")
    ap.add_argument("--max-steps", type=int, default=-1, help="Override max_steps (-1 uses epochs from config)")
    ap.add_argument("--max-seq-len", type=int, default=0, help="Override max_seq_len from config")
    ap.add_argument(
        "--mask-empty-think",
        action="store_true",
        help="Mask empty `<think></think>` closing tokens on action-only turns without reasoning_content",
    )
    ap.add_argument(
        "--reasoning-effort",
        choices=["xhigh", "high", "low", "off"],
        default="high",
        help="Qwen4ChatEncoder reasoning_effort level (default: high, matching basalt runtime)",
    )
    ap.add_argument("--inspect-sample", type=int, default=-1, help="Inspect mask for sample index N and exit")
    ap.add_argument("--export-dtype", choices=["bf16", "fp16", "fp32"], default="bf16")
    args = ap.parse_args()

    cfg = json.loads(args.config.read_text(encoding="utf-8"))
    tcfg = cfg["training"]
    if args.max_seq_len > 0:
        tcfg["max_seq_len"] = args.max_seq_len

    samples = load_jsonl_samples(args.data, args.dagger_data, args.dagger_repeat)
    if not samples:
        raise ValueError("No training samples loaded.")

    if args.inspect_sample >= 0:
        inspect_sample(
            samples[args.inspect_sample],
            cfg,
            mask_empty_think=args.mask_empty_think,
            reasoning_effort=args.reasoning_effort,
        )
        return 0

    random.Random(int(tcfg.get("seed", 42))).shuffle(samples)

    import torch
    from transformers import Trainer, TrainingArguments

    model, tokenizer, meta = load_qwen4_for_lora(cfg)
    log.info("Model loaded: %s", meta)
    model = attach_basalt_lora(model, cfg)

    log.info(
        "Tokenizing %d samples (max_seq_len=%d, mask_empty_think=%s, reasoning_effort=%s)...",
        len(samples),
        tcfg["max_seq_len"],
        args.mask_empty_think,
        args.reasoning_effort,
    )
    train_ds = AssistantOnlyDataset(
        samples=samples,
        tokenizer=tokenizer,
        max_seq_len=int(tcfg["max_seq_len"]),
        mask_empty_think=args.mask_empty_think,
        reasoning_effort=args.reasoning_effort,
    )
    if len(train_ds) == 0:
        raise ValueError("Dataset has 0 usable examples after tokenization.")

    first_stats = summarize_mask(train_ds[0]["input_ids"], train_ds[0]["labels"])
    log.info("Sample[0] assistant-only mask stats: %s", first_stats)

    max_steps = 30 if args.smoke else args.max_steps
    save_steps = 30 if args.smoke else int(tcfg.get("save_steps", 100))

    args.output.mkdir(parents=True, exist_ok=True)
    training_args = TrainingArguments(
        output_dir=str(args.output),
        num_train_epochs=float(tcfg.get("epochs", 2)),
        max_steps=max_steps,
        per_device_train_batch_size=int(tcfg.get("per_device_batch_size", 1)),
        gradient_accumulation_steps=int(tcfg.get("grad_accum_steps", 16)),
        learning_rate=float(tcfg.get("learning_rate", 1e-4)),
        warmup_ratio=float(tcfg.get("warmup_ratio", 0.05)),
        weight_decay=float(tcfg.get("weight_decay", 0.01)),
        lr_scheduler_type=str(tcfg.get("lr_scheduler", "cosine")),
        max_grad_norm=float(tcfg.get("max_grad_norm", 1.0)),
        optim=str(tcfg.get("optim", "paged_adamw_8bit")),
        bf16=True,
        fp16=False,
        logging_steps=int(tcfg.get("logging_steps", 5)),
        save_steps=save_steps,
        save_total_limit=4,
        group_by_length=True,
        dataloader_pin_memory=True,
        report_to="none",
        seed=int(tcfg.get("seed", 42)),
        remove_unused_columns=False,
    )

    trainer = Trainer(
        model=model,
        args=training_args,
        train_dataset=train_ds,
        data_collator=PadCollator(tokenizer.pad_token_id),
    )

    trainer.train()

    raw_export = args.output / "adapter_raw"
    basalt_export = args.output / "basalt_ready"
    model.save_pretrained(str(raw_export))
    report = normalize_adapter(raw_export, basalt_export, dtype=args.export_dtype)
    (args.output / "basalt_compat_report.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")

    log.info("Exported basalt-ready adapter -> %s", basalt_export)
    log.info("Compat report: ok=%s ordinary_file=%.2fMiB recommended_--lora-vram-mib=%d",
             report["ok"], report["ordinary_file_mib"], report["recommended_lora_vram_mib"])
    if not report["ok"]:
        log.error("Basalt compatibility check FAILED: %s", report["errors"])
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
