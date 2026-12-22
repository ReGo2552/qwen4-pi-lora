#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' quadrant_brush_examples.json | python3 -B quadrant_brush.py
    ;;
  --inventory)
    jq -re '.[] | .label' quadrant_brush_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_quadrant_brush_cases test_quadrant_brush_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
