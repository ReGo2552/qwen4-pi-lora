#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash poster-islands.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '[[1,0],[0,1]]' '[[0,0],[1,1]]'
check '[]' '[]'
printf '%s\n' 'Examples passed'
