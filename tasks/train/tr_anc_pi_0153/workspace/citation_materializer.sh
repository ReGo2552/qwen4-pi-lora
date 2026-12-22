#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
program="$root/citation_materializer.jq"
case "${1:---records}" in
  --records)
    exec jq -c -L "$root" -f "$program"
    ;;
  --collect)
    jq -c -L "$root" -f "$program" | jq -s '.'
    ;;
  --catalog)
    if [ "$#" -ne 2 ]; then printf 'usage: %s --catalog PATH\n' "$0" >&2; exit 2; fi
    jq -ce 'if type == "array" then .[].input else error("catalog must be an array") end' "$2" |
        jq -c -L "$root" -f "$program"
    ;;
  *)
    printf 'supported modes: --records, --collect or --catalog PATH\n' >&2
    exit 2
    ;;
esac
