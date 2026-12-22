#!/usr/bin/env bash
set -euo pipefail
cd "${WORKSPACE_DIR:-/workspace}"
tester="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
oracle="${VERIFY_DIR:-/verify}/emblem-deck-checks.mjs"
node --check emblem-deck-inputs.mjs
node --check emblem-deck-engine.mjs
node --check emblem-deck-desk.mjs
node emblem-deck-smoke.mjs
for size in 1280x800 390x844; do
  node "$tester" --file "$PWD/index.html" --root "$PWD" --spec "$oracle" --viewports "$size" --timeout-ms 6000
done
