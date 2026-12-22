#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' warning_capture_examples.json | python3 -B warning_capture.py
    ;;
  --inventory)
    jq -re '.[] | .label' warning_capture_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_warning_capture_cases test_warning_capture_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
