#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' serial_matcher_examples.json | python3 -B serial_matcher.py
    ;;
  --inventory)
    jq -re '.[] | .label' serial_matcher_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_serial_matcher_cases test_serial_matcher_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
