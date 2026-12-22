#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' hinted_hand_examples.json | python3 -B hinted_hand.py
    ;;
  --inventory)
    jq -re '.[] | .label' hinted_hand_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_hinted_hand_cases test_hinted_hand_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
