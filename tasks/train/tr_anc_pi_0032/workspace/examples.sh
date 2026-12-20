#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash ribbon-prefix.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '[[1,2,1],[1,1,2]]' '[1]'
check '[["a"]]' '["a"]'
printf '%s\n' 'Examples passed'
