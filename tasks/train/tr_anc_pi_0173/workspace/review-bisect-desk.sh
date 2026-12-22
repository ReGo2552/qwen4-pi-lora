#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' bisect_desk_examples.json | python3 -B bisect_desk.py
    ;;
  --inventory)
    jq -re '.[] | .label' bisect_desk_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_bisect_desk_cases test_bisect_desk_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
