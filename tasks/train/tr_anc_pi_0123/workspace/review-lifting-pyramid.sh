#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:---example}" in
  --example)
    jq -ce '.[0].input' lifting_pyramid_examples.json | python3 -B lifting_pyramid.py
    ;;
  --inventory)
    jq -re '.[] | .label' lifting_pyramid_examples.json
    ;;
  --smoke)
    python3 -B -m unittest -q test_lifting_pyramid_cases test_lifting_pyramid_io
    ;;
  *)
    printf 'usage: %s [--example|--inventory|--smoke]\n' "$0" >&2
    exit 2
    ;;
esac
