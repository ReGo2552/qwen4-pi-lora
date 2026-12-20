#!/usr/bin/env bash
set -euo pipefail
verify_dir="${VERIFY_DIR:-/verify}"
workspace_dir="${WORKSPACE_DIR:-/workspace}"
web_script="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$workspace_dir"
node --check responsive-proof.js
node --check panel.js
for size in 1280x800 390x844; do
  node "$web_script" --file "$PWD/index.html" --root "$PWD" --spec "$verify_dir/web_checks.mjs" --viewports "$size" --timeout-ms 12000
done
