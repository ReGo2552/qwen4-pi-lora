#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' dance_progression_examples.json | python3 -B dance_progression.py
    ;;
  --inventory)
    jq -re '.[] | .label' dance_progression_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_dance_progression_cases test_dance_progression_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
