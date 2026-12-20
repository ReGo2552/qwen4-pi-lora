#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash punch-mask.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '{"width":3,"passes":[[1,1],[0,2]]}' '[1,0,1]'
check '{"width":0,"passes":[[3]]}' '[]'
printf '%s\n' 'Examples passed'
