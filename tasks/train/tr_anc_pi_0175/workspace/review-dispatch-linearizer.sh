#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' dispatch_linearizer_examples.json | python3 -B dispatch_linearizer.py
    ;;
  --inventory)
    jq -re '.[] | .label' dispatch_linearizer_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_dispatch_linearizer_cases test_dispatch_linearizer_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
