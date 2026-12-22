#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' territory_proof_examples.json | python3 -B territory_proof.py
    ;;
  --inventory)
    jq -re '.[] | .label' territory_proof_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_territory_proof_cases test_territory_proof_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
