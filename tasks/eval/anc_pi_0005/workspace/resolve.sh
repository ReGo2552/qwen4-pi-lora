#!/usr/bin/env bash
# Load the shipped defaults and view overlays alongside this script; the request is on stdin.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
jq -c --slurpfile defaults "$here/defaults.json" --slurpfile views "$here/views.json" -f "$here/resolve.jq"
