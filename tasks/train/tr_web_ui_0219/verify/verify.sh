#!/usr/bin/env bash
set -euo pipefail
cd "${WORKSPACE_DIR:-/workspace}"
tester="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
oracle="${VERIFY_DIR:-/verify}/soprano-duct-checks.mjs"
node --check soprano-duct-inputs.mjs
node --check soprano-duct-engine.mjs
node --check soprano-duct-desk.mjs
node soprano-duct-smoke.mjs
for size in 1280x800 390x844; do
  node "$tester" --file "$PWD/index.html" --root "$PWD" --spec "$oracle" --viewports "$size" --timeout-ms 6000
done
