#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
exec jq -c --slurpfile people "$here/directory.json" -f "$here/credits.jq"
