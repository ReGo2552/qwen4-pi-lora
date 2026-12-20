"""Single-GPU A100/H100 loader for Qwen/Qwen4-35B-A3B with CPU-offloaded PLE and FP32 router.

Why custom loading is required for Qwen4-35B-A3B:
1. Full BF16 checkpoint is ~106 GiB (~38.15 GiB PLE/Engram n-gram table at layer 1 +
   ~65.3 GiB decoder + MTP head + vision tower). Keeping the static PLE table in CPU RAM
   with an explicit CPU-lookup forward wrapper (preventing accelerate's AlignDevicesHook
   from migrating 38 GiB onto CUDA!) + loading the decoder in 4-bit NF4 (QLoRA) leaves
   ~50+ GiB free VRAM on an 80 GB A100 for 16K contexts.
2. In pure BF16, top-8 routing across 256 MoE experts exhibits ~32% boundary ties that add
   gradient noise; forcing the router projection into FP32 stabilizes LoRA convergence.
3. Qwen4-35B-A3B includes `mtp.layers.0.{self_attn,mlp.shared_expert}` and `model.visual`
   which share submodule suffix names with decoder layers. We explicitly resolve decoder
   target module paths strictly under `language_model.layers.*` (or `model.layers.*` for
   text-only loaders) so ZERO LoRA weights ever attach to `mtp` or `visual` and the
   resulting adapter is 100% compatible with `basalt-qwen4-lora`.
"""

from __future__ import annotations

import logging
import re
from typing import Any, Sequence

log = logging.getLogger(__name__)

DECODER_LAYER_RE = re.compile(r"^(?:model\.)?(?:language_model\.)?layers\.(\d+)\.(.+)$")


def resolve_decoder_target_modules(
    module_names: Sequence[str],
    suffixes: Sequence[str],
) -> list[str]:
    """Expand short target suffixes (e.g. `self_attn.q_proj`) into exact decoder module paths.

    Strictly excludes `mtp.*` and `visual.*` so PEFT never attaches LoRA weights to
    Qwen4's Multi-Token Prediction head or vision tower (which basalt-qwen4-lora rejects).
    """
    matched: list[str] = []
    seen: set[str] = set()
    suffix_list = list(suffixes)

    for name in module_names:
        if not name or name in seen:
            continue
        if name.startswith("mtp.") or ".mtp." in name:
            continue
        if name.startswith("visual.") or ".visual." in name:
            continue
        m = DECODER_LAYER_RE.match(name)
        if not m:
            continue
        rel_subpath = m.group(2)
        for suf in suffix_list:
            if name == suf or rel_subpath == suf or name.endswith("." + suf):
                matched.append(name)
                seen.add(name)
                break
    return sorted(matched)


def attach_fp32_router_hooks(model: Any) -> int:
    """Wrap MoE router/gate linear layers to compute logits in FP32 with stable precision."""
    import torch
    import torch.nn.functional as F

    patched = 0
    for name, module in model.named_modules():
        if not name.endswith(".mlp.gate"):
            continue
        if ".mtp." in name or name.startswith("mtp."):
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


def _move_tensors(obj: Any, device: Any, non_blocking: bool = False) -> Any:
    import torch

    if isinstance(obj, torch.Tensor):
        return obj.to(device, non_blocking=non_blocking)
    if isinstance(obj, tuple):
        return tuple(_move_tensors(x, device, non_blocking=non_blocking) for x in obj)
    if isinstance(obj, list):
        return [_move_tensors(x, device, non_blocking=non_blocking) for x in obj]
    if isinstance(obj, dict):
        return {k: _move_tensors(v, device, non_blocking=non_blocking) for k, v in obj.items()}
    return obj


def _find_first_cuda_device(obj: Any) -> Any | None:
    import torch

    if isinstance(obj, torch.Tensor) and obj.is_cuda:
        return obj.device
    if isinstance(obj, (tuple, list)):
        for x in obj:
            d = _find_first_cuda_device(x)
            if d is not None:
                return d
    if isinstance(obj, dict):
        for v in obj.values():
            d = _find_first_cuda_device(v)
            if d is not None:
                return d
    return None


def offload_ple_tables_to_cpu(model: Any, target_device: str = "cuda:0") -> int:
    """Pin Qwen4's static layer-1 ple_embedding (ngram_embedding + offsets + multipliers) on CPU.

    Unlike a naive `.to('cpu')` (which crashes with device mismatch) or accelerate's
    AlignDevicesHook (which pulls the 38 GiB table back onto CUDA and OOMs), this keeps the
    entire `ple_embedding` module permanently on CPU, strips any accelerate offload hooks on it,
    and wraps forward() to copy only the tiny integer index tensors to CPU and the lookup
    output back to CUDA.
    """
    import torch

    try:
        from accelerate.hooks import remove_hook_from_module
    except ImportError:
        remove_hook_from_module = None

    wrapped = 0
    for name, module in model.named_modules():
        if not name.endswith("ple.ple_embedding"):
            continue

        if remove_hook_from_module is not None:
            remove_hook_from_module(module, recurse=True)

        module.to("cpu")
        for p in module.parameters():
            p.requires_grad_(False)

        orig_forward = module.forward

        def make_cpu_lookup_forward(orig_fn: Any, fallback_dev: str):
            def cpu_lookup_forward(*args: Any, **kwargs: Any) -> Any:
                out_dev = _find_first_cuda_device(args) or _find_first_cuda_device(kwargs)
                cpu_args = _move_tensors(args, "cpu")
                cpu_kwargs = _move_tensors(kwargs, "cpu")
                with torch.no_grad():
                    out = orig_fn(*cpu_args, **cpu_kwargs)
                dst = out_dev if out_dev is not None else torch.device(fallback_dev)
                return _move_tensors(out, dst, non_blocking=True)

            return cpu_lookup_forward

        module._orig_forward = orig_forward
        module.forward = make_cpu_lookup_forward(orig_forward, target_device)
        wrapped += 1
    return wrapped


def build_qwen4_device_map(ple_device: str = "cpu", num_layers: int = 40) -> dict[str, Any]:
    """Disjoint HF device_map keeping vision, MTP, and layer-1 ple_embedding off GPU.

    Every key is strictly disjoint (no key is a prefix of another) so accelerate's
    dispatch_model loads the ~38 GiB BF16 n-gram table straight into CPU RAM without
    ever spiking GPU VRAM.
    """
    dmap: dict[str, Any] = {
        "model.language_model.embed_tokens": 0,
        "model.language_model.hyper_connection_mixer": 0,
        "lm_head": 0,
        "model.visual": "cpu",
        "mtp": "cpu",
    }
    for i in range(num_layers):
        if i == 1 and ple_device == "cpu":
            dmap["model.language_model.layers.1.attn_hyper_connection"] = 0
            dmap["model.language_model.layers.1.linear_attn"] = 0
            dmap["model.language_model.layers.1.mlp"] = 0
            dmap["model.language_model.layers.1.mlp_hyper_connection"] = 0
            dmap["model.language_model.layers.1.ple.conv1d"] = 0
            dmap["model.language_model.layers.1.ple.key_proj"] = 0
            dmap["model.language_model.layers.1.ple.value_proj"] = 0
            dmap["model.language_model.layers.1.ple.norm_conv"] = 0
            dmap["model.language_model.layers.1.ple.norm_key"] = 0
            dmap["model.language_model.layers.1.ple.norm_query"] = 0
            dmap["model.language_model.layers.1.ple.ple_embedding"] = "cpu"
        else:
            dmap[f"model.language_model.layers.{i}"] = 0
    return dmap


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

    # Path 2: Standard HF Transformers + optional 4-bit NF4 QLoRA + CPU PLE lookup + FP32 router
    from transformers import AutoModelForImageTextToText

    quant_cfg = None
    if load_in_4bit:
        quant_cfg = BitsAndBytesConfig(
            load_in_4bit=True,
            bnb_4bit_quant_type="nf4",
            bnb_4bit_use_double_quant=True,
            bnb_4bit_compute_dtype=torch.bfloat16,
            llm_int8_skip_modules=["lm_head", "mlp.gate", "visual", "mtp", "ple", "ngram_embedding"],
        )

    device_map = build_qwen4_device_map(ple_device=ple_device)
    log.info("Loading %s via transformers (load_in_4bit=%s, ple_device=%s)...", base_model_id, load_in_4bit, ple_device)
    model = AutoModelForImageTextToText.from_pretrained(
        base_model_id,
        quantization_config=quant_cfg,
        torch_dtype=torch.bfloat16,
        device_map=device_map,
        trust_remote_code=True,
    )

    # Freeze unused auxiliary towers (vision & MTP)
    for attr_path in (("model", "visual"), ("mtp",)):
        obj = model
        for a in attr_path:
            obj = getattr(obj, a, None)
            if obj is None:
                break
        if obj is not None:
            for p in obj.parameters():
                p.requires_grad_(False)

    if load_in_4bit:
        from peft import prepare_model_for_kbit_training

        model = prepare_model_for_kbit_training(
            model,
            use_gradient_checkpointing=True,
            gradient_checkpointing_kwargs={"use_reentrant": False},
        )
    else:
        model.gradient_checkpointing_enable(gradient_checkpointing_kwargs={"use_reentrant": False})

    # Attach CPU-PLE lookup wrapper and FP32 router AFTER kbit preparation so hooks stay intact
    if ple_device == "cpu":
        meta["ple_modules_cpu"] = offload_ple_tables_to_cpu(model, target_device="cuda:0")

    if fp32_router:
        meta["fp32_routers_patched"] = attach_fp32_router_hooks(model)

    model.config.use_cache = False
    return model, tokenizer, meta


def attach_basalt_lora(model: Any, cfg: dict[str, Any]) -> Any:
    """Attach PEFT LoRA strictly targeting basalt-qwen4-lora supported decoder projection families."""
    from peft import LoraConfig, get_peft_model

    lcfg = cfg["lora"]
    raw_targets = list(lcfg["target_modules"])
    all_module_names = [n for n, _ in model.named_modules()]
    resolved_targets = resolve_decoder_target_modules(all_module_names, raw_targets)
    if not resolved_targets:
        raise ValueError(
            f"Resolved 0 decoder target modules from {raw_targets}; check model architecture."
        )
    log.info("Resolved %d exact decoder target modules (excluding mtp & visual).", len(resolved_targets))

    target_parameters = lcfg.get("target_parameters")
    if target_parameters:
        # Adapt prefix automatically if loaded via text-only autohalo (`model.layers.*`)
        param_names = {n for n, _ in model.named_parameters()}
        resolved_params: list[str] = []
        for tp in target_parameters:
            if tp in param_names:
                resolved_params.append(tp)
            else:
                alt = tp.replace("model.language_model.layers.", "model.layers.", 1)
                if alt in param_names:
                    resolved_params.append(alt)
                else:
                    raise ValueError(f"target_parameter not found in model: {tp}")
        target_parameters = resolved_params

    kwargs: dict[str, Any] = {
        "r": int(lcfg["r"]),
        "lora_alpha": int(lcfg["lora_alpha"]),
        "lora_dropout": float(lcfg.get("lora_dropout", 0.05)),
        "use_rslora": bool(lcfg.get("use_rslora", False)),
        "target_modules": resolved_targets,
        "bias": "none",
        "task_type": "CAUSAL_LM",
    }

    if target_parameters:
        kwargs["target_parameters"] = list(target_parameters)
        if lcfg.get("routed_rank"):
            kwargs["rank_pattern"] = {tp: int(lcfg["routed_rank"]) for tp in target_parameters}
        if lcfg.get("routed_alpha"):
            kwargs["alpha_pattern"] = {tp: int(lcfg["routed_alpha"]) for tp in target_parameters}

    peft_config = LoraConfig(**kwargs)
    peft_model = get_peft_model(model, peft_config)

    # Safety assertion: zero LoRA params on mtp or visual
    bad_params = [
        n for n, p in peft_model.named_parameters()
        if p.requires_grad and (".mtp." in n or ".visual." in n)
    ]
    if bad_params:
        raise RuntimeError(f"Unexpected trainable LoRA parameters outside decoder: {bad_params[:5]}")

    peft_model.print_trainable_parameters()
    return peft_model
