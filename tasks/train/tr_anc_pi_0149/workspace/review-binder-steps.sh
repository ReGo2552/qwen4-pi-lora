#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' binder_steps_examples.json | python3 -B binder_steps.py
    ;;
  --inventory)
    jq -re '.[] | .label' binder_steps_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_binder_steps_cases test_binder_steps_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
