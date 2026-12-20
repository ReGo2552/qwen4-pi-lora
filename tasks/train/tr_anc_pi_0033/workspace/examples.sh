#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash ink-shelf.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '[1,2,0,1]' '{"start":0,"length":2}'
check '[]' '{"start":null,"length":0}'
printf '%s\n' 'Examples passed'
