#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' axis_calibration_examples.json | python3 -B axis_calibration.py
    ;;
  --inventory)
    jq -re '.[] | .label' axis_calibration_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_axis_calibration_cases test_axis_calibration_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
