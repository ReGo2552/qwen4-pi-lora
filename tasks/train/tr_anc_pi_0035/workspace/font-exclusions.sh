#!/usr/bin/env bash
set -euo pipefail
root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "$root/lib/command.sh"
destination=stdout
stream_mode=single
input_path=-
while (( $# )); do
  case "$1" in
    --help) usage; exit 0 ;;
    --lines) stream_mode=lines; shift ;;
    --file)
      (( $# >= 2 )) || die '--file needs a path'
      input_path="$2"
      shift 2 ;;
    --) shift; break ;;
    *) die "unknown argument: $1" ;;
  esac
done
(( $# == 0 )) || die 'unexpected positional arguments'
run_filter "$root/font-exclusions.jq" "$root/lib" "$stream_mode" "$input_path"
