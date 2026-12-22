#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' path_tolerance_examples.json | python3 -B path_tolerance.py
    ;;
  --inventory)
    jq -re '.[] | .label' path_tolerance_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_path_tolerance_cases test_path_tolerance_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
