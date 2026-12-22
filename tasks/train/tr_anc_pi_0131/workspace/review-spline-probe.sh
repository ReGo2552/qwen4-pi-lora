#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' spline_probe_examples.json | python3 -B spline_probe.py
    ;;
  --inventory)
    jq -re '.[] | .label' spline_probe_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_spline_probe_cases test_spline_probe_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
