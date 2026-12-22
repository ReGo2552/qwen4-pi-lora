#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' numstat_shelves_examples.json | python3 -B numstat_shelves.py
    ;;
  --inventory)
    jq -re '.[] | .label' numstat_shelves_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_numstat_shelves_cases test_numstat_shelves_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
