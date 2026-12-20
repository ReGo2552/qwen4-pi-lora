#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$WORKSPACE_DIR"
node --check "library.mjs"
node --check "clock.mjs"
node --check "chapters.mjs"
node --check "cli.mjs"
node "$VERIFY_DIR/check.mjs"
