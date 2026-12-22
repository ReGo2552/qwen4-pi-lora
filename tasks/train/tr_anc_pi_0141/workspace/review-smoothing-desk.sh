#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' smoothing_desk_examples.json | python3 -B smoothing_desk.py
    ;;
  --inventory)
    jq -re '.[] | .label' smoothing_desk_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_smoothing_desk_cases test_smoothing_desk_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
