#!/usr/bin/env bash
# Render or verify one documented mirror_lettering case by its literal label.
# No temporary input files and no dependencies from a package registry.
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
usage() {
  printf '%s\n' 'usage: bash mirror_lettering-example.sh --list | --show NAME | --verify NAME' >&2
  exit 2
}
case ${1-} in
  --list)
    [[ $# == 1 ]] || usage
    jq -r '.[].case' "$root/mirror_lettering_examples.json"
    ;;
  --show|--verify)
    [[ $# == 2 ]] || usage
    item=$(jq -ce --arg k "$2" 'map(select(.case == $k)) | if length == 1 then .[0] else error("unknown case") end' "$root/mirror_lettering_examples.json")
    answer=$(jq -c '.input' <<<"$item" | python3 -B "$root/mirror_lettering.py")
    if [[ $1 == --show ]]; then
      jq . <<<"$answer"
    else
      jq -ne --argjson row "$item" --argjson value "$answer" '$row.expected == $value' >/dev/null
      printf 'OK: %s\n' "$2"
    fi
    ;;
  *) usage ;;
esac
