#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' gesture_lattice_examples.json | python3 -B gesture_lattice.py
    ;;
  --inventory)
    jq -re '.[] | .label' gesture_lattice_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_gesture_lattice_cases test_gesture_lattice_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
