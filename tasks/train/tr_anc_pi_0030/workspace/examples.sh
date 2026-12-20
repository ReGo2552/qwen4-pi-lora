#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash shortest-mark.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '["art","artist","axe"]' '["art.","arti","ax"]'
check '["q"]' '["q"]'
printf '%s\n' 'Examples passed'
