#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' monotone_blocks_examples.json | python3 -B monotone_blocks.py
    ;;
  --inventory)
    jq -re '.[] | .label' monotone_blocks_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_monotone_blocks_cases test_monotone_blocks_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
