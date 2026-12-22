#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' heap_proof_examples.json | python3 -B heap_proof.py
    ;;
  --inventory)
    jq -re '.[] | .label' heap_proof_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_heap_proof_cases test_heap_proof_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
