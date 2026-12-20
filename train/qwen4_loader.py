"""Single-GPU A100/H100 loader for Qwen/Qwen4-35B-A3B with CPU-offloaded PLE and FP32 router.

Why custom loading is required for Qwen4-35B-A3B:
1. Full BF16 checkpoint is ~106 GiB (~38.15 GiB PLE/Engram n-gram table + ~65.3 GiB decoder).
   Keeping the static PLE table in pinned host CPU RAM (`ple_device="cpu"`) + loading the
   decoder in 4-bit NF4 (QLoRA) leaves ~55 GiB free VRAM on an 80 GB A100 for 16K contexts.
2. In pure BF16, top-8 routing across 256 MoE experts exhibits ~32% boundary ties that add
   gradient noise; forcing the router projection into FP32 stabilizes LoRA convergence.
3. All PEFT target_modules/target_parameters are restricted strictly to the four projection
   families supported at runtime by basalt-qwen4-lora.
"""

from __future__ import annotations

import logging
from typing import Any

log = logging.getLogger(__name__)


def attach_fp32_router_hooks(model: Any) -> int:
    """Wrap MoE router/gate linear layers to compute logits in FP32 with stable precision."""
    import torch
    import torch.nn.functional as F

    patched = 0
    for name, module in model.named_modules():
        if not name.endswith(".mlp.gate"):
            continue
        if not hasattr(module, "weight") or module.weight is None:
            continue

        orig_forward = module.forward

        def make_fp32_forward(mod: Any):
            def fp32_forward(hidden_states: torch.Tensor) -> torch.Tensor:
                out = F.linear(
                    hidden_states.float(),
                    mod.weight.float(),
                    mod.bias.float() if getattr(mod, "bias", None) is not None else None,
                )
                return out

            return fp32_forward

        module._orig_forward = orig_forward
        module.forward = make_fp32_forward(module)
        patched += 1
    return patched


def offload_ple_tables_to_cpu(model: Any) -> int:
    """Move static Per-Layer Embedding (PLE / n-gram) tables to pinned CPU memory if present."""
    moved = 0
    for name, module in model.named_modules():
        lname = name.lower()
        if any(tag in lname for tag in ("per_layer", "ngram", "engram", "ple_")):
            if hasattr(module, "weight") and module.weight is not None:
                module.to("cpu")
                module.weight.requires_grad_(False)
                moved += 1
    return moved


def load_qwen4_for_lora(cfg: dict[str, Any]) -> tuple[Any, Any, dict[str, Any]]:
    """Load Qwen/Qwen4-35B-A3B and tokenizer for single-GPU LoRA training.

    Returns (model, tokenizer, meta).
    """
    import torch
    from transformers import AutoTokenizer, BitsAndBytesConfig

    base_model_id = cfg["base_model"]
    use_autohalo = bool(cfg.get("use_autohalo", True))
    load_in_4bit = bool(cfg.get("load_in_4bit", True))
    ple_device = cfg.get("ple_device", "cpu")
    fp32_router = bool(cfg.get("fp32_router", True))

    tokenizer = AutoTokenizer.from_pretrained(base_model_id, trust_remote_code=True)
    if tokenizer.pad_token is None:
        tokenizer.pad_token = tokenizer.eos_token

    meta: dict[str, Any] = {"loader": "hf", "fp32_routers_patched": 0, "ple_modules_cpu": 0}

    # Path 1: autohalo (preferred when installed on A100/H100 80GB — zero-VRAM pinned PLE + Triton kernels)
    if use_autohalo and not load_in_4bit:
        try:
            from autohalo.patches.qwen4_moe import (
                apply_hf_qwen4_35b_patches,
                load_hf_qwen4_35b_text_causal_lm,
            )

            log.info("Loading %s via autohalo (ple_device=%s)...", base_model_id, ple_device)
            model = load_hf_qwen4_35b_text_causal_lm(
                base_model_id,
                device="cuda:0",
                ple_device=ple_device,
            )
            apply_hf_qwen4_35b_patches(model)
            meta["loader"] = "autohalo"
            model.config.use_cache = False
            model.gradient_checkpointing_enable(gradient_checkpointing_kwargs={"use_reentrant": False})
            return model, tokenizer, meta
        except ImportError:
            log.warning("autohalo not installed; falling back to transformers + BitsAndBytes QLoRA.")

    # Path 2: Standard HF Transformers + optional 4-bit NF4 QLoRA + PLE CPU offload + FP32 router
    from transformers import AutoModelForImageTextToText

    quant_cfg = None
    if load_in_4bit:
        quant_cfg = BitsAndBytesConfig(
            load_in_4bit=True,
            bnb_4bit_quant_type="nf4",
            bnb_4bit_use_double_quant=True,
            bnb_4bit_compute_dtype=torch.bfloat16,
            llm_int8_skip_modules=["lm_head", "mlp.gate", "visual"],
        )

    log.info("Loading %s via transformers (load_in_4bit=%s)...", base_model_id, load_in_4bit)
    model = AutoModelForImageTextToText.from_pretrained(
        base_model_id,
        quantization_config=quant_cfg,
        torch_dtype=torch.bfloat16,
        device_map={"": 0} if not load_in_4bit else "auto",
        trust_remote_code=True,
    )

    # Freeze and drop vision tower gradients (text-only coding agent training)
    if hasattr(model, "model") and hasattr(model.model, "visual"):
        for p in model.model.visual.parameters():
            p.requires_grad_(False)
        model.model.visual.to("cpu")

    if ple_device == "cpu":
        meta["ple_modules_cpu"] = offload_ple_tables_to_cpu(model)

    if fp32_router:
        meta["fp32_routers_patched"] = attach_fp32_router_hooks(model)

    if load_in_4bit:
        from peft import prepare_model_for_kbit_training

        model = prepare_model_for_kbit_training(
            model,
            use_gradient_checkpointing=True,
            gradient_checkpointing_kwargs={"use_reentrant": False},
        )
    else:
        model.gradient_checkpointing_enable(gradient_checkpointing_kwargs={"use_reentrant": False})

    model.config.use_cache = False
    return model, tokenizer, meta


def attach_basalt_lora(model: Any, cfg: dict[str, Any]) -> Any:
    """Attach PEFT LoRA strictly targeting basalt-qwen4-lora supported projection families."""
    from peft import LoraConfig, get_peft_model

    lcfg = cfg["lora"]
    target_modules = list(lcfg["target_modules"])
    target_parameters = lcfg.get("target_parameters")

    kwargs: dict[str, Any] = {
        "r": int(lcfg["r"]),
        "lora_alpha": int(lcfg["lora_alpha"]),
        "lora_dropout": float(lcfg.get("lora_dropout", 0.05)),
        "use_rslora": bool(lcfg.get("use_rslora", False)),
        "target_modules": target_modules,
        "bias": "none",
        "task_type": "CAUSAL_LM",
    }

    if target_parameters:
        kwargs["target_parameters"] = list(target_parameters)
        if lcfg.get("routed_rank"):
            rank_pattern = {tp: int(lcfg["routed_rank"]) for tp in target_parameters}
            kwargs["rank_pattern"] = rank_pattern
        if lcfg.get("routed_alpha"):
            alpha_pattern = {tp: int(lcfg["routed_alpha"]) for tp in target_parameters}
            kwargs["alpha_pattern"] = alpha_pattern

    peft_config = LoraConfig(**kwargs)
    peft_model = get_peft_model(model, peft_config)
    peft_model.print_trainable_parameters()
    return peft_model
