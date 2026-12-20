#!/usr/bin/env bash
set -euo pipefail
root="${1:?path to the export directory}"
here="$(cd "$(dirname "$0")" && pwd)"
(cd "$root" && find . -type f -name '*.csv' -print) | node "$here/list.mjs"
