#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' trailer_tail_examples.json | python3 -B trailer_tail.py
    ;;
  --inventory)
    jq -re '.[] | .label' trailer_tail_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_trailer_tail_cases test_trailer_tail_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
