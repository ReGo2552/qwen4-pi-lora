#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash needle-spool.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '[{"kind":"spool","color":"r"},{"kind":"cut"},{"kind":"stitch","count":3}]' '[]'
check '[]' '[]'
printf '%s\n' 'Examples passed'
