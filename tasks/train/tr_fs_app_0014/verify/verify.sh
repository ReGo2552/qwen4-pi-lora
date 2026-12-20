#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB_SCRIPT="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$WORKSPACE_DIR"
build="$(mktemp -d)"
test_source="$(mktemp ./zz_check_XXXXXXXX_test.go)"
pid=""
finish() {
  if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  rm -f "$test_source"
  rm -rf "$build"
}
trap finish EXIT
cp "$VERIFY_DIR/hidden_test.go" "$test_source"
go vet ./...
go test -race -timeout 20s -count=1 ./...
node --check ui/desk.js && node --check ui/proof-frame.js
go build -o "$build/server" .
for screen in 1280x800 390x844; do
  : > "$build/address"
  ADDR=127.0.0.1:0 "$build/server" > "$build/address" 2>"$build/errors" &
  pid=$!
  for _ in {1..120}; do
    [[ -s "$build/address" ]] && break
    kill -0 "$pid" || { cat "$build/errors"; exit 1; }
    sleep .05
  done
  read -r base < "$build/address"
  [[ "$base" == http://127.0.0.1:* ]]
  node "$VERIFY_WEB_SCRIPT" --url "$base/" --spec "$VERIFY_DIR/web_checks.mjs" --viewports "$screen" --timeout-ms 10000 --check-overflow
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  pid=""
done
