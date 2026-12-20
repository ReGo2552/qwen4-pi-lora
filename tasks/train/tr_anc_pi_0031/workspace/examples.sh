#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash strip-matching.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '[["a","c","b"],["b","c","a"],["a","b","c"]]' '[{"layers":["a","b","c"],"count":1},{"layers":["a","c","b"],"count":2}]'
check '[]' '[]'
printf '%s\n' 'Examples passed'
