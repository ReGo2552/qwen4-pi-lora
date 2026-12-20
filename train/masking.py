"""Assistant-only loss masking and message normalization for Qwen4-35B-A3B SFT.

Every non-assistant token (system prompt, user prompt, tool results like `read` file
contents and `go test` logs) is masked with IGNORE_INDEX (-100) so LoRA capacity is
spent strictly on assistant reasoning, tool calls, and concise final answers.
"""

from __future__ import annotations

import json
from typing import Any, Sequence

IGNORE_INDEX = -100


def flatten_content(content: Any) -> str:
    """Convert OpenAI string or [{"type":"text","text":"..."}] content to plain string."""
    if content is None:
        return ""
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        parts: list[str] = []
        for item in content:
            if isinstance(item, dict) and item.get("text"):
                parts.append(str(item["text"]))
            elif isinstance(item, str):
                parts.append(item)
        return "\n".join(parts)
    return str(content)


def normalize_messages_for_hf(messages: Sequence[dict[str, Any]]) -> list[dict[str, Any]]:
    """Normalize curated pi-dataset messages into HF tokenizer.apply_chat_template format.

    - Flattens multimodal text arrays to strings (Qwen4 text-only training).
    - Parses JSON-string tool_call.function.arguments into dicts when required by Qwen chat template.
    - Preserves reasoning_content when present.
    """
    out: list[dict[str, Any]] = []
    for msg in messages:
        role = msg.get("role", "")
        entry: dict[str, Any] = {"role": role}
        text = flatten_content(msg.get("content"))

        if role == "assistant":
            entry["content"] = text
            rc = msg.get("reasoning_content") or msg.get("reasoning")
            if rc:
                entry["reasoning_content"] = str(rc)
            tcs = msg.get("tool_calls") or []
            if tcs:
                norm_tcs = []
                for tc in tcs:
                    fn = tc.get("function") or {}
                    raw_args = fn.get("arguments", "{}")
                    if isinstance(raw_args, str):
                        try:
                            parsed_args = json.loads(raw_args)
                        except json.JSONDecodeError:
                            parsed_args = raw_args
                    else:
                        parsed_args = raw_args
                    norm_tcs.append(
                        {
                            "id": tc.get("id", ""),
                            "type": tc.get("type", "function"),
                            "function": {
                                "name": fn.get("name", ""),
                                "arguments": parsed_args,
                            },
                        }
                    )
                entry["tool_calls"] = norm_tcs
        elif role == "tool":
            entry["content"] = text
            if msg.get("tool_call_id"):
                entry["tool_call_id"] = msg["tool_call_id"]
            if msg.get("name"):
                entry["name"] = msg["name"]
        else:
            entry["content"] = text
        out.append(entry)
    return out


def find_subsequence_spans(
    token_ids: Sequence[int],
    start_seq: Sequence[int],
    end_seq: Sequence[int],
    include_end: bool = True,
) -> list[tuple[int, int]]:
    """Locate all non-overlapping [start, end) token index spans delimited by start_seq..end_seq.

    Returned span starts *after* start_seq (so the `<|im_start|>assistant\n` header itself
    stays masked) and ends *after* end_seq when include_end=True (so `<|im_end|>` IS trained).
    """
    spans: list[tuple[int, int]] = []
    n = len(token_ids)
    s_len = len(start_seq)
    e_len = len(end_seq)
    if s_len == 0 or e_len == 0 or n < s_len + e_len:
        return spans

    i = 0
    while i <= n - s_len:
        if list(token_ids[i : i + s_len]) == list(start_seq):
            body_start = i + s_len
            j = body_start
            found_end = -1
            while j <= n - e_len:
                if list(token_ids[j : j + e_len]) == list(end_seq):
                    found_end = j + e_len if include_end else j
                    break
                j += 1
            if found_end == -1:
                # Truncated final assistant turn: supervise through sequence end.
                spans.append((body_start, n))
                break
            spans.append((body_start, found_end))
            i = j + e_len
        else:
            i += 1
    return spans


def build_assistant_only_labels(
    input_ids: Sequence[int],
    assistant_header_ids: Sequence[int],
    im_end_ids: Sequence[int],
    empty_think_ids: Sequence[int] | None = None,
    mask_empty_think: bool = False,
) -> list[int]:
    """Create labels identical to input_ids on assistant turns and IGNORE_INDEX everywhere else.

    When mask_empty_think=True and an assistant turn starts with empty_think_ids (e.g.
    `<think>\n\n</think>\n` injected by a chat template when reasoning_content is omitted),
    those empty-think placeholder tokens are masked out so action-only SFT batches do not
    suppress Qwen4's reasoning ability on harder problems.
    """
    labels = [IGNORE_INDEX] * len(input_ids)
    spans = find_subsequence_spans(input_ids, assistant_header_ids, im_end_ids, include_end=True)

    et = list(empty_think_ids) if (mask_empty_think and empty_think_ids) else []
    et_len = len(et)

    for start, end in spans:
        cur = start
        if et_len > 0 and cur + et_len <= end and list(input_ids[cur : cur + et_len]) == et:
            cur += et_len
        for idx in range(cur, end):
            labels[idx] = input_ids[idx]
    return labels


def tokenize_sft_example(
    sample: dict[str, Any],
    tokenizer: Any,
    max_seq_len: int = 16384,
    mask_empty_think: bool = False,
) -> dict[str, list[int]]:
    """Render a curated pi-dataset JSONL sample with Qwen4 chat template + assistant-only labels."""
    messages = normalize_messages_for_hf(sample["messages"])
    tools = sample.get("tools") or None

    rendered = tokenizer.apply_chat_template(
        messages,
        tools=tools,
        tokenize=False,
        add_generation_prompt=False,
    )
    encoded = tokenizer(
        rendered,
        add_special_tokens=False,
        truncation=True,
        max_length=max_seq_len,
    )
    input_ids: list[int] = encoded["input_ids"]
    attention_mask: list[int] = encoded["attention_mask"]

    header_ids = tokenizer.encode("<|im_start|>assistant\n", add_special_tokens=False)
    im_end_ids = tokenizer.encode("<|im_end|>", add_special_tokens=False)
    empty_think_ids = tokenizer.encode("<think>\n\n</think>\n", add_special_tokens=False)

    labels = build_assistant_only_labels(
        input_ids=input_ids,
        assistant_header_ids=header_ids,
        im_end_ids=im_end_ids,
        empty_think_ids=empty_think_ids,
        mask_empty_think=mask_empty_think,
    )
    return {
        "input_ids": input_ids,
        "attention_mask": attention_mask,
        "labels": labels,
    }


def summarize_mask(input_ids: Sequence[int], labels: Sequence[int]) -> dict[str, Any]:
    """Return quick sanity statistics for verifying assistant-only loss coverage."""
    total = len(input_ids)
    supervised = sum(1 for x in labels if x != IGNORE_INDEX)
    return {
        "total_tokens": total,
        "supervised_tokens": supervised,
        "masked_tokens": total - supervised,
        "supervised_ratio": round(supervised / total, 4) if total else 0.0,
    }
