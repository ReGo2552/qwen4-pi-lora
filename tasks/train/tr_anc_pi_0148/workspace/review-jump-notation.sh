#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' jump_notation_examples.json | python3 -B jump_notation.py
    ;;
  --inventory)
    jq -re '.[] | .label' jump_notation_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_jump_notation_cases test_jump_notation_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
