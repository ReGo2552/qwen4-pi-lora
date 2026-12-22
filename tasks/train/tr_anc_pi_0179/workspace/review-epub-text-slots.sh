#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' epub_text_slots_examples.json | python3 -B epub_text_slots.py
    ;;
  --inventory)
    jq -re '.[] | .label' epub_text_slots_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_epub_text_slots_cases test_epub_text_slots_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
