#!/usr/bin/env bash
set -euo pipefail
# Dispatch relative to this installation, not the folder containing the documents.
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
exec node "$here/review.mjs" "$@"
