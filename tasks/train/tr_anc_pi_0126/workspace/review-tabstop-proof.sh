#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' tabstop_proof_examples.json | python3 -B tabstop_proof.py
    ;;
  --inventory)
    jq -re '.[] | .label' tabstop_proof_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_tabstop_proof_cases test_tabstop_proof_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
