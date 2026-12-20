#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$WORKSPACE_DIR"
tmp="$(mktemp -d)"
testfile="$(mktemp ./zz_holdout_XXXXXX_test.go)"
pid=""
finish() {
  if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  rm -f "$testfile"
  rm -rf "$tmp"
}
trap finish EXIT
node --check static/app.js
cp "$VERIFY_DIR/hidden_test.go" "$testfile"
go vet ./...
go test -race -count=1 ./...
go build -o "$tmp/app" .
# Probe loopback ports in the documented 187xx sandbox range.
# There is a short check-to-bind interval, so retry if another run wins it.
port=0
for try in {1..4}; do
  port="$(node -e 'const net=require("node:net"),start=Math.floor(Math.random()*100);function probe(i){if(i===100){process.exit(1)}const port=18700+(start+i)%100,s=net.createServer();s.once("error",()=>probe(i+1));s.listen(port,"127.0.0.1",()=>{console.log(port);s.close()})}probe(0)')"
  ADDR="127.0.0.1:$port" "$tmp/app" >"$tmp/server.log" 2>&1 &
  pid=$!
  for _ in {1..60}; do
    if ! kill -0 "$pid" 2>/dev/null; then break; fi
    if curl --silent --fail --max-time 1 "http://127.0.0.1:$port/" >/dev/null; then break 2; fi
    sleep .05
  done
  kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; pid=""
done
[[ -n "$pid" ]] && kill -0 "$pid" || { cat "$tmp/server.log"; exit 1; }
node "$VERIFY_WEB" --url "http://127.0.0.1:$port/" --spec "$VERIFY_DIR/web_checks.mjs" --viewports "1280x800,390x844" --check-overflow
