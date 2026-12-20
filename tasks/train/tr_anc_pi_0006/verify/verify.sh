#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB_SCRIPT="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
export GOPROXY=off GOWORK=off
cd "$WORKSPACE_DIR"
node "$VERIFY_DIR/check.mjs"
