#!/usr/bin/env bash
set -euo pipefail
cd "${WORKSPACE_DIR:-/workspace}"
tester="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
oracle="${VERIFY_DIR:-/verify}/tent-pairings-checks.mjs"
node --check tent-pairings-inputs.mjs
node --check tent-pairings-engine.mjs
node --check tent-pairings-desk.mjs
node tent-pairings-smoke.mjs
for size in 1280x800 390x844; do
  node "$tester" --file "$PWD/index.html" --root "$PWD" --spec "$oracle" --viewports "$size" --timeout-ms 6000
done
