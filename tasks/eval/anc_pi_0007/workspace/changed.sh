#!/usr/bin/env bash
set -euo pipefail
repo="${1:?repository}"
base="${2:?base ref}"
tip="${3:?tip ref}"
here="$(cd "$(dirname "$0")" && pwd)"
git -C "$repo" diff --no-renames --name-only -z "$base" -- modules/ | node "$here/modules.mjs"
