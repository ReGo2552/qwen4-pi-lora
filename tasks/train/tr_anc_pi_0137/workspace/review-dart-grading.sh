#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' dart_grading_examples.json | python3 -B dart_grading.py
    ;;
  --inventory)
    jq -re '.[] | .label' dart_grading_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_dart_grading_cases test_dart_grading_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
