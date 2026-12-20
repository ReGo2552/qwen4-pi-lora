#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
check() {
  local actual
  actual="$(printf '%s' "$1" | bash ligature-run.sh --lines)"
  jq -en --argjson actual "$actual" --argjson expected "$2" '$actual == $expected' >/dev/null
}
check '{"text":"fff","rules":[{"from":"f","to":"F"},{"from":"ff","to":"Z"}]}' '"ZF"'
check '{"text":"abc","rules":[]}' '"abc"'
printf '%s\n' 'Examples passed'
