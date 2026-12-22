#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' author_aliases_examples.json | python3 -B author_aliases.py
    ;;
  --inventory)
    jq -re '.[] | .label' author_aliases_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_author_aliases_cases test_author_aliases_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
