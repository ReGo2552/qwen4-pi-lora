#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' tangent_plate_examples.json | python3 -B tangent_plate.py
    ;;
  --inventory)
    jq -re '.[] | .label' tangent_plate_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_tangent_plate_cases test_tangent_plate_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
