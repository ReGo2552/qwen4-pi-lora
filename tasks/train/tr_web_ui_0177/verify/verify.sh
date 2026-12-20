#!/usr/bin/env bash
set -euo pipefail
cd "${WORKSPACE_DIR:-/workspace}"
checker="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
tests="${VERIFY_DIR:-/verify}"
node harbour-tiles-smoke.mjs
node --check harbour-tiles-panel.mjs
node --check harbour-tiles-state.mjs
for viewport in 1280x800 390x844; do
  node "$checker" --file "$PWD/index.html" --root "$PWD" --spec "$tests/component_checks.mjs" --viewports "$viewport" --timeout-ms 6000
done
