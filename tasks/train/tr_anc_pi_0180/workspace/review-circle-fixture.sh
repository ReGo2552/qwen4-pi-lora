#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' circle_fixture_examples.json | python3 -B circle_fixture.py
    ;;
  --inventory)
    jq -re '.[] | .label' circle_fixture_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_circle_fixture_cases test_circle_fixture_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
