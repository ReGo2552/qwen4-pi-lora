#!/usr/bin/env bash
set -euo pipefail

VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"

cd "${WORKSPACE_DIR}"
node --check app.js
node "${VERIFY_WEB}" --file "${WORKSPACE_DIR}/index.html" --spec "${VERIFY_DIR}/web_checks.mjs" --viewports "1280x800,390x844" --check-overflow
