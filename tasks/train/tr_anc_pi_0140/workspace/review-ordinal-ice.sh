#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' ordinal_ice_examples.json | python3 -B ordinal_ice.py
    ;;
  --inventory)
    jq -re '.[] | .label' ordinal_ice_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_ordinal_ice_cases test_ordinal_ice_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
