#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' diorama_painter_examples.json | python3 -B diorama_painter.py
    ;;
  --inventory)
    jq -re '.[] | .label' diorama_painter_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_diorama_painter_cases test_diorama_painter_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
