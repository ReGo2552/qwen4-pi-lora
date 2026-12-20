#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash palette-first.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '[["red","blue",null],["red"]]' '{"palette":["red","blue"],"indices":[[0,1,null],[0]]}'
check '[]' '{"palette":[],"indices":[]}'
printf '%s\n' 'Examples passed'
