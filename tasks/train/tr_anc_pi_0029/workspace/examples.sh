#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash bands-reader.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '["brown","black","gold","silver"]' '{"centiohm":100,"tolerance":10}'
check '["red","black","black","gold"]' '{"centiohm":2000,"tolerance":5}'
printf '%s\n' 'Examples passed'
