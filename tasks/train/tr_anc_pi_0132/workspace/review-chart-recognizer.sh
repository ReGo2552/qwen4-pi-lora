#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' chart_recognizer_examples.json | python3 -B chart_recognizer.py
    ;;
  --inventory)
    jq -re '.[] | .label' chart_recognizer_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_chart_recognizer_cases test_chart_recognizer_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
