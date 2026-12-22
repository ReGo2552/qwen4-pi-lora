#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' quadratic_contours_examples.json | python3 -B quadratic_contours.py
    ;;
  --inventory)
    jq -re '.[] | .label' quadratic_contours_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_quadratic_contours_cases test_quadratic_contours_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
