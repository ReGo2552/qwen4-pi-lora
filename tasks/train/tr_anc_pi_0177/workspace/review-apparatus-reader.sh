#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' apparatus_reader_examples.json | python3 -B apparatus_reader.py
    ;;
  --inventory)
    jq -re '.[] | .label' apparatus_reader_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_apparatus_reader_cases test_apparatus_reader_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
