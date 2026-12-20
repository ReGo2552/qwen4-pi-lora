#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash font-exclusions.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '{"rows":[["Elm","bold"]],"rules":[{"family":"Elm","face":"bold","decision":"deny"},{"family":"*","face":"*","decision":"allow"}],"default":"allow"}' '["deny"]'
check '{"rows":[["Oak","italic"]],"rules":[],"default":"deny"}' '["deny"]'
printf '%s\n' 'Examples passed'
