import json
import struct
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from masking import (
    IGNORE_INDEX,
    build_assistant_only_labels,
    normalize_messages_for_hf,
    summarize_mask,
)
from verify_basalt_compat import verify_adapter


def write_dummy_safetensors(path: Path, tensors: dict[str, tuple[list[int], str]]) -> None:
    """Write a valid minimal safetensors file without requiring torch/safetensors installed."""
    dtype_sizes = {"F32": 4, "BF16": 2, "F16": 2}
    header = {}
    offset = 0
    payload = bytearray()
    for name, (shape, dtype) in tensors.items():
        numel = 1
        for d in shape:
            numel *= d
        nbytes = numel * dtype_sizes[dtype]
        header[name] = {"dtype": dtype, "shape": shape, "data_offsets": [offset, offset + nbytes]}
        payload.extend(b"\x00" * nbytes)
        offset += nbytes
    hdr_bytes = json.dumps(header).encode("utf-8")
    with path.open("wb") as f:
        f.write(struct.pack("<Q", len(hdr_bytes)))
        f.write(hdr_bytes)
        f.write(payload)


class TestMaskingAndBasaltCompat(unittest.TestCase):
    def test_assistant_only_masking_and_empty_think(self):
        # Synthetic token ids:
        # header = [100, 101], end = [200], empty_think = [300, 301]
        # [sys: 1,2,3] [user: 4,5] [hdr 100,101] [empty 300,301] [tool_call 6,7,8] [end 200]
        # [tool_out: 9,10,11,12] [hdr 100,101] [ans 13,14] [end 200]
        ids = [1, 2, 3, 4, 5, 100, 101, 300, 301, 6, 7, 8, 200, 9, 10, 11, 12, 100, 101, 13, 14, 200]

        labels_keep_think = build_assistant_only_labels(
            ids, assistant_header_ids=[100, 101], im_end_ids=[200], empty_think_ids=[300, 301], mask_empty_think=False
        )
        # System, user, headers, and tool output MUST be -100
        for idx in [0, 1, 2, 3, 4, 5, 6, 13, 14, 15, 16, 17, 18]:
            self.assertEqual(labels_keep_think[idx], IGNORE_INDEX, f"idx {idx} should be masked")
        # Assistant tokens + <|im_end|> MUST be supervised
        for idx in [7, 8, 9, 10, 11, 12, 19, 20, 21]:
            self.assertEqual(labels_keep_think[idx], ids[idx], f"idx {idx} should be supervised")

        labels_mask_empty = build_assistant_only_labels(
            ids, assistant_header_ids=[100, 101], im_end_ids=[200], empty_think_ids=[300, 301], mask_empty_think=True
        )
        # Empty think placeholder [300, 301] masked, real tool call [6,7,8,200] supervised
        self.assertEqual(labels_mask_empty[7], IGNORE_INDEX)
        self.assertEqual(labels_mask_empty[8], IGNORE_INDEX)
        self.assertEqual(labels_mask_empty[9], 6)
        stats = summarize_mask(ids, labels_mask_empty)
        self.assertEqual(stats["supervised_tokens"], 7)

    def test_normalize_messages_for_hf(self):
        raw = [
            {"role": "system", "content": "You are pi."},
            {"role": "user", "content": [{"type": "text", "text": "Fix bug"}]},
            {
                "role": "assistant",
                "content": None,
                "tool_calls": [
                    {"id": "c1", "type": "function", "function": {"name": "read", "arguments": '{"path":"a.go"}'}}
                ],
            },
            {"role": "tool", "tool_call_id": "c1", "name": "read", "content": "package a"},
        ]
        norm = normalize_messages_for_hf(raw)
        self.assertEqual(norm[1]["content"], "Fix bug")
        self.assertEqual(norm[2]["tool_calls"][0]["function"]["arguments"], {"path": "a.go"})

    def test_verify_basalt_compat_accepts_supported_and_rejects_bad(self):
        with tempfile.TemporaryDirectory() as tmp:
            ok_dir = Path(tmp) / "ok_adapter"
            ok_dir.mkdir()
            (ok_dir / "adapter_config.json").write_text(
                json.dumps(
                    {
                        "peft_type": "LORA",
                        "r": 16,
                        "lora_alpha": 32,
                        "target_modules": [
                            "self_attn.q_proj",
                            "linear_attn.out_proj",
                            "mlp.shared_expert.down_proj",
                        ],
                    }
                ),
                encoding="utf-8",
            )
            write_dummy_safetensors(
                ok_dir / "adapter_model.safetensors",
                {
                    "base_model.model.model.language_model.layers.3.self_attn.q_proj.lora_A.weight": ([16, 2048], "BF16"),
                    "base_model.model.model.language_model.layers.3.self_attn.q_proj.lora_B.weight": ([4096, 16], "BF16"),
                    "base_model.model.model.language_model.layers.0.linear_attn.out_proj.lora_A.weight": ([16, 4096], "BF16"),
                    "base_model.model.model.language_model.layers.0.linear_attn.out_proj.lora_B.weight": ([2048, 16], "BF16"),
                    "base_model.model.model.language_model.layers.0.mlp.shared_expert.down_proj.lora_A.weight": ([16, 512], "BF16"),
                    "base_model.model.model.language_model.layers.0.mlp.shared_expert.down_proj.lora_B.weight": ([2048, 16], "BF16"),
                },
            )
            rep = verify_adapter(ok_dir)
            self.assertTrue(rep["ok"], rep)
            self.assertEqual(rep["families"], {"qsa": 2, "deltanet": 2, "shared_expert": 2, "routed_experts": 0})
            self.assertFalse(rep["needs_prefix_normalization"])

            bad_dir = Path(tmp) / "bad_adapter"
            bad_dir.mkdir()
            (bad_dir / "adapter_config.json").write_text(
                json.dumps({"peft_type": "LORA", "r": 8, "lora_alpha": 16, "target_modules": ".*q_proj$"}),
                encoding="utf-8",
            )
            write_dummy_safetensors(
                bad_dir / "adapter_model.safetensors",
                {
                    "base_model.model.model.language_model.layers.0.linear_attn.in_proj_qkv.lora_A.weight": ([8, 2048], "BF16"),
                },
            )
            bad_rep = verify_adapter(bad_dir)
            self.assertFalse(bad_rep["ok"])
            self.assertGreaterEqual(len(bad_rep["errors"]), 2)


if __name__ == "__main__":
    unittest.main()
