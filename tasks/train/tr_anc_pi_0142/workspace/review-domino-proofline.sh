#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' domino_proofline_examples.json | python3 -B domino_proofline.py
    ;;
  --inventory)
    jq -re '.[] | .label' domino_proofline_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_domino_proofline_cases test_domino_proofline_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
