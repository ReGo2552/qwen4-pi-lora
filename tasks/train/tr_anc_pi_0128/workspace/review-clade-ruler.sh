#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' clade_ruler_examples.json | python3 -B clade_ruler.py
    ;;
  --inventory)
    jq -re '.[] | .label' clade_ruler_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_clade_ruler_cases test_clade_ruler_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
