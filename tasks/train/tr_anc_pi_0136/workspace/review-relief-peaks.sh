#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' relief_peaks_examples.json | python3 -B relief_peaks.py
    ;;
  --inventory)
    jq -re '.[] | .label' relief_peaks_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_relief_peaks_cases test_relief_peaks_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
