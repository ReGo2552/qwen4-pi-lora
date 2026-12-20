# Common options for an offline transformation filter.
# A record stream is never slurped; multiple records produce separate JSON lines.
die() {
  printf '%s\n' "$*" >&2
  exit 2
}

usage() {
  printf '%s\n' \
    "Usage: bash $(basename -- "$0") [--file FILE] [--lines]" \
    'With no file, read JSON from standard input.' \
    'A source path of - also denotes standard input.' \
    'Use --lines for compact, newline-delimited output.' \
    'The single-document mode pretty-prints the transformed JSON.'
}

run_filter() {
  local program="$1"
  local library="$2"
  local mode="$3"
  local src="$4"
  local -a options
  options=(-L "$library" -f "$program")
  case "$mode" in
    lines) options=(-c "${options[@]}") ;;
    single) ;;
    *) die "unknown output style: $mode" ;;
  esac
  case "$src" in
    -) jq "${options[@]}" ;;
    *)
      [[ -f "$src" ]] || die 'input must be a regular file'
      jq "${options[@]}" < "$src"
      ;;
  esac
}
