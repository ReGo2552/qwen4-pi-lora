#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}" # Node CLI; no browser
export GOPROXY=off GOWORK=off
cd "$WORKSPACE_DIR"
node "$VERIFY_DIR/hidden.mjs"
