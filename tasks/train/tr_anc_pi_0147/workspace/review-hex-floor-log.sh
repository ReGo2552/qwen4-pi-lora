#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' hex_floor_log_examples.json | python3 -B hex_floor_log.py
    ;;
  --inventory)
    jq -re '.[] | .label' hex_floor_log_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_hex_floor_log_cases test_hex_floor_log_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
