#!/usr/bin/env bash
# Render or verify one documented revision_hunks case by its literal label.
# No temporary input files and no dependencies from a package registry.
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
usage() {
  printf '%s\n' 'usage: bash revision_hunks-example.sh --list | --show NAME | --verify NAME' >&2
  exit 2
}
case ${1-} in
  --list)
    [[ $# == 1 ]] || usage
    jq -r '.[].case' "$root/revision_hunks_examples.json"
    ;;
  --show|--verify)
    [[ $# == 2 ]] || usage
    item=$(jq -ce --arg k "$2" 'map(select(.case == $k)) | if length == 1 then .[0] else error("unknown case") end' "$root/revision_hunks_examples.json")
    answer=$(jq -c '.input' <<<"$item" | python3 -B "$root/revision_hunks.py")
    if [[ $1 == --show ]]; then
      jq . <<<"$answer"
    else
      jq -ne --argjson row "$item" --argjson value "$answer" '$row.expected == $value' >/dev/null
      printf 'OK: %s\n' "$2"
    fi
    ;;
  *) usage ;;
esac
