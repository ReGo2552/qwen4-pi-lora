#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' meld_notebook_examples.json | python3 -B meld_notebook.py
    ;;
  --inventory)
    jq -re '.[] | .label' meld_notebook_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_meld_notebook_cases test_meld_notebook_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
