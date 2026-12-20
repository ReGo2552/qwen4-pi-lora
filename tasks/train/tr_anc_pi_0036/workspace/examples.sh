#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash dot-labels.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '["a\"b"]' '"digraph {\n  n0 [label=\"a\\\"b\"];\n}"'
check '[]' '"digraph {\n}"'
printf '%s\n' 'Examples passed'
