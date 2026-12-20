#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB_SCRIPT="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
for js in "$WORKSPACE_DIR"/*.js; do
  [ -f "$js" ] || continue
  node --input-type=module --check < "$js"
done
node "$VERIFY_WEB_SCRIPT" --file "$WORKSPACE_DIR/index.html" --spec "$VERIFY_DIR/web_checks.mjs" --viewports 1280x800,390x844 --check-overflow
