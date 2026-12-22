#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' ephemeris_strip_examples.json | python3 -B ephemeris_strip.py
    ;;
  --inventory)
    jq -re '.[] | .label' ephemeris_strip_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_ephemeris_strip_cases test_ephemeris_strip_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
