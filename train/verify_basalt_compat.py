#!/usr/bin/env python3
"""Verify, normalize, and Model-Soup PEFT LoRA adapters for basalt-qwen4-lora.

Checks every requirement enforced by ReGo2552/basalt-qwen4-lora:
1. adapter_config.json has peft_type == "LORA" and target_modules is a JSON array (NOT regex).
2. Every tensor in adapter_model.safetensors belongs to one of the 4 supported projection families:
   - QSA full attention:     layers.{i}.self_attn.{q_proj,k_proj,v_proj,o_proj}
   - DeltaNet linear attn:   layers.{i}.linear_attn.out_proj
   - Shared expert:          layers.{i}.mlp.shared_expert.down_proj
   - Routed experts (opt):   layers.{i}.mlp.experts(.down_proj) via target_parameters
3. Tensor prefix uses canonical `base_model.model.model.language_model.layers.{i}.*`
   (can auto-normalize from `base_model.model.model.layers.{i}.*` when trained via text-only loader).
4. Reports exact ordinary (VRAM) and routed (mapped RAM) byte budgets + recommended --lora-vram-mib.
5. Supports Stage 6 Model Soup linear averaging across 2+ safetensors checkpoints.

Examples:
  python train/verify_basalt_compat.py --adapter G:/models/Qwen4-35B-A3B-Basalt/adapters/pi-adapted
  python train/verify_basalt_compat.py --adapter out/sft_v1 --normalize-out out/sft_v1_basalt --dtype bf16
  python train/verify_basalt_compat.py --soup ckpt_a ckpt_b --out out/soup_v1
"""

from __future__ import annotations

import argparse
import json
import math
import os
import re
import shutil
import struct
import sys
from pathlib import Path
from typing import Any

SUPPORTED_KEY_RE = re.compile(
    r"^base_model\.model\.model(?:\.language_model)?\.layers\.(\d+)\."
    r"(?:"
    r"self_attn\.(q_proj|k_proj|v_proj|o_proj)|"
    r"linear_attn\.out_proj|"
    r"mlp\.shared_expert\.down_proj|"
    r"mlp\.experts(?:\.down_proj)?"
    r")\.(lora_A|lora_B)(?:\.[a-zA-Z0-9_]+)?\.weight$"
)

DTYPE_BYTES = {
    "F64": 8,
    "F32": 4,
    "F16": 2,
    "BF16": 2,
    "I8": 1,
    "U8": 1,
}


def read_safetensors_header(path: Path) -> dict[str, Any]:
    """Read safetensors metadata header without requiring torch or safetensors installed."""
    with path.open("rb") as f:
        header_len = struct.unpack("<Q", f.read(8))[0]
        raw = f.read(header_len).decode("utf-8")
    return json.loads(raw)


def verify_adapter(adapter_dir: Path) -> dict[str, Any]:
    cfg_path = adapter_dir / "adapter_config.json"
    st_path = adapter_dir / "adapter_model.safetensors"

    errors: list[str] = []
    warnings: list[str] = []

    if not cfg_path.is_file():
        errors.append(f"Missing {cfg_path}")
        return {"ok": False, "errors": errors, "warnings": warnings}
    if not st_path.is_file():
        errors.append(f"Missing {st_path}")
        return {"ok": False, "errors": errors, "warnings": warnings}

    cfg = json.loads(cfg_path.read_text(encoding="utf-8"))
    if cfg.get("peft_type") != "LORA":
        errors.append(f"peft_type={cfg.get('peft_type')!r}, expected 'LORA'")

    tm = cfg.get("target_modules")
    if not isinstance(tm, list):
        errors.append(
            f"target_modules must be a JSON array for basalt-qwen4-lora (got {type(tm).__name__}: {tm!r})"
        )

    hdr = read_safetensors_header(st_path)
    keys = sorted(k for k in hdr.keys() if k != "__metadata__")
    if not keys:
        errors.append("adapter_model.safetensors contains 0 tensors")

    ordinary_bytes_fp32 = 0
    ordinary_bytes_file = 0
    routed_bytes_fp32 = 0
    routed_layers: set[int] = set()
    families: dict[str, int] = {"qsa": 0, "deltanet": 0, "shared_expert": 0, "routed_experts": 0}
    needs_prefix_norm = False

    for k in keys:
        m = SUPPORTED_KEY_RE.match(k)
        if not m:
            errors.append(f"Unsupported tensor key for basalt-qwen4-lora: {k}")
            continue

        if ".model.language_model.layers." not in k:
            needs_prefix_norm = True

        layer_idx = int(m.group(1))
        meta = hdr[k]
        shape = meta["shape"]
        dtype = meta["dtype"]
        numel = 1
        for dim in shape:
            numel *= int(dim)
        file_bytes = numel * DTYPE_BYTES.get(dtype, 4)

        if ".mlp.experts" in k:
            families["routed_experts"] += 1
            routed_layers.add(layer_idx)
            routed_bytes_fp32 += numel * 4
        else:
            if ".self_attn." in k:
                families["qsa"] += 1
            elif ".linear_attn.out_proj" in k:
                families["deltanet"] += 1
            elif ".mlp.shared_expert.down_proj" in k:
                families["shared_expert"] += 1
            ordinary_bytes_file += file_bytes
            ordinary_bytes_fp32 += numel * 4

    if needs_prefix_norm:
        warnings.append(
            "Keys use `base_model.model.model.layers.*` without `.language_model.`; "
            "run with --normalize-out to match canonical Qwen4 multimodal PEFT keys."
        )

    routed_mib_fp32 = routed_bytes_fp32 / (1024 * 1024)
    if routed_mib_fp32 > 160.0:
        warnings.append(
            f"Routed expert LoRA FP32 footprint ({routed_mib_fp32:.1f} MiB) exceeds "
            "basalt-qwen4-lora's 160 MiB mapped-RAM ceiling (kRoutedBytes)."
        )

    # basalt stores ordinary LoRA weights in VRAM (BF16/FP16 or FP32); recommend headroom safely
    ordinary_mib_fp32 = ordinary_bytes_fp32 / (1024 * 1024)
    ordinary_mib_file = ordinary_bytes_file / (1024 * 1024)
    rec_vram_mib = max(4, min(105, int(math.ceil(ordinary_mib_fp32 * 1.15))))

    return {
        "ok": len(errors) == 0,
        "adapter": str(adapter_dir),
        "r": cfg.get("r"),
        "lora_alpha": cfg.get("lora_alpha"),
        "tensor_count": len(keys),
        "families": families,
        "routed_layer_count": len(routed_layers),
        "ordinary_file_mib": round(ordinary_mib_file, 2),
        "ordinary_fp32_mib": round(ordinary_mib_fp32, 2),
        "routed_fp32_mib": round(routed_mib_fp32, 2),
        "recommended_lora_vram_mib": rec_vram_mib,
        "needs_prefix_normalization": needs_prefix_norm,
        "errors": errors,
        "warnings": warnings,
    }


def normalize_adapter(src_dir: Path, dst_dir: Path, dtype: str = "keep") -> dict[str, Any]:
    """Normalize tensor key prefixes, check NaN/Inf, cast dtype if requested, and verify."""
    import torch
    from safetensors.torch import load_file, save_file

    dst_dir.mkdir(parents=True, exist_ok=True)
    cfg = json.loads((src_dir / "adapter_config.json").read_text(encoding="utf-8"))

    # Ensure target_modules is a JSON list and normalize any text-only `model.layers.` paths
    if isinstance(cfg.get("target_modules"), str):
        raise ValueError("Cannot auto-convert regex target_modules; pass explicit list in training config.")
    if isinstance(cfg.get("target_modules"), list):
        cfg["target_modules"] = [
            m.replace("model.layers.", "model.language_model.layers.", 1)
            if isinstance(m, str) and m.startswith("model.layers.")
            else m
            for m in cfg["target_modules"]
        ]
    if isinstance(cfg.get("target_parameters"), list):
        cfg["target_parameters"] = [
            m.replace("model.layers.", "model.language_model.layers.", 1)
            if isinstance(m, str) and m.startswith("model.layers.")
            else m
            for m in cfg["target_parameters"]
        ]

    tensors = load_file(str(src_dir / "adapter_model.safetensors"), device="cpu")
    out_tensors: dict[str, torch.Tensor] = {}

    cast_dtype = {"keep": None, "bf16": torch.bfloat16, "fp16": torch.float16, "fp32": torch.float32}[dtype]

    for k, v in tensors.items():
        if not torch.isfinite(v).all():
            raise ValueError(f"Non-finite values (NaN/Inf) found in tensor {k}")
        new_k = k
        if new_k.startswith("base_model.model.model.layers."):
            new_k = new_k.replace(
                "base_model.model.model.layers.",
                "base_model.model.model.language_model.layers.",
                1,
            )
        # Strip .default adapter name segment if present (basalt expects *.lora_A.weight)
        new_k = new_k.replace(".lora_A.default.weight", ".lora_A.weight").replace(
            ".lora_B.default.weight", ".lora_B.weight"
        )
        out_tensors[new_k] = v.to(cast_dtype).contiguous() if cast_dtype is not None else v.contiguous()

    save_file(out_tensors, str(dst_dir / "adapter_model.safetensors"))
    (dst_dir / "adapter_config.json").write_text(json.dumps(cfg, indent=2) + "\n", encoding="utf-8")
    return verify_adapter(dst_dir)


def model_soup(adapter_dirs: list[Path], out_dir: Path, weights: list[float] | None = None) -> dict[str, Any]:
    """Linearly average 2+ LoRA checkpoints (Stage 6 Model Soup) in FP32 and save."""
    import torch
    from safetensors.torch import load_file, save_file

    if len(adapter_dirs) < 2:
        raise ValueError("Model Soup requires at least 2 adapter checkpoints.")
    if weights is None:
        weights = [1.0 / len(adapter_dirs)] * len(adapter_dirs)
    else:
        total = sum(weights)
        weights = [w / total for w in weights]

    loaded = [load_file(str(d / "adapter_model.safetensors"), device="cpu") for d in adapter_dirs]
    ref_keys = sorted(loaded[0].keys())
    for idx, sd in enumerate(loaded[1:], start=1):
        if sorted(sd.keys()) != ref_keys:
            raise ValueError(f"Checkpoint {adapter_dirs[idx]} keys differ from {adapter_dirs[0]}")

    merged: dict[str, torch.Tensor] = {}
    for k in ref_keys:
        orig_dtype = loaded[0][k].dtype
        acc = torch.zeros_like(loaded[0][k], dtype=torch.float32)
        for sd, w in zip(loaded, weights):
            acc += sd[k].float() * w
        merged[k] = acc.to(orig_dtype).contiguous()

    out_dir.mkdir(parents=True, exist_ok=True)
    save_file(merged, str(out_dir / "adapter_model.safetensors"))
    shutil.copy2(adapter_dirs[0] / "adapter_config.json", out_dir / "adapter_config.json")
    return verify_adapter(out_dir)


def main() -> int:
    ap = argparse.ArgumentParser(description="Verify / normalize / soup LoRA adapters for basalt-qwen4-lora")
    ap.add_argument("--adapter", type=Path, help="PEFT adapter directory to verify")
    ap.add_argument("--normalize-out", type=Path, help="Optional output directory for normalized basalt-ready adapter")
    ap.add_argument("--dtype", choices=["keep", "bf16", "fp16", "fp32"], default="keep")
    ap.add_argument("--soup", type=Path, nargs="+", help="2+ adapter directories to average (Model Soup)")
    ap.add_argument("--soup-weights", type=float, nargs="+", help="Optional weights matching --soup")
    ap.add_argument("--out", type=Path, help="Output directory for --soup")
    args = ap.parse_args()

    if args.soup:
        if not args.out:
            ap.error("--out is required with --soup")
        report = model_soup(args.soup, args.out, args.soup_weights)
    elif args.adapter:
        if args.normalize_out:
            report = normalize_adapter(args.adapter, args.normalize_out, dtype=args.dtype)
        else:
            report = verify_adapter(args.adapter)
    else:
        ap.error("Provide --adapter or --soup")

    print(json.dumps(report, indent=2))
    return 0 if report.get("ok") else 1


if __name__ == "__main__":
    sys.exit(main())
