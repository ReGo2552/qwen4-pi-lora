#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB_SCRIPT="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
VERIFY_DIR="$(cd "$VERIFY_DIR" && pwd)"
cd "$WORKSPACE_DIR"
tmp="$(mktemp -d)"
testfile="$(mktemp ./zz_holdout_XXXXXX_test.go)"
pid=""
stop_app(){ if [[ -n "$pid" ]];then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true;pid="";fi; }
cleanup(){ stop_app; rm -f -- "$testfile"; rm -rf -- "$tmp"; }
trap cleanup EXIT
cp "$VERIFY_DIR/api_test.go" "$testfile"
node --check static/console.js
node --check static/insight.js
go vet ./...
go test -race -timeout 20s -count=1 ./...
go build -o "$tmp/app" .
# Start the binary itself on the first port it can bind. Its socket stays held until the run ends.
for vp in 1280x800 390x844; do
 ready=0
 start=$((RANDOM % 100))
 for ((i=0;i<100;i++)); do
  port=$((18700+(start+i)%100))
  # Probe the candidate before launch and verify the actual process stays alive.
  # A competing job can still take it in between; the outer loop retries.
  if ! node -e 'const s=require("node:net").createServer();s.once("error",()=>process.exit(1));s.listen(+process.argv[1],"127.0.0.1",()=>s.close())' "$port" >/dev/null 2>&1;then continue;fi
  ADDR="127.0.0.1:$port" "$tmp/app" >"$tmp/server.log" 2>&1 & pid=$!
  for ((k=0;k<60;k++));do
   if ! kill -0 "$pid" 2>/dev/null; then break; fi
   if curl --silent --fail --max-time 1 "http://127.0.0.1:$port/api/concordance" > /dev/null && kill -0 "$pid" 2>/dev/null;then ready=1;break;fi
   sleep .04
  done
  if [[ $ready == 1 ]]; then break; fi
  stop_app
 done
 if [[ $ready != 1 ]]; then cat "$tmp/server.log";exit 1;fi
 node "$VERIFY_WEB_SCRIPT" --url "http://127.0.0.1:$port/" --spec "$VERIFY_DIR/browser.mjs" --viewports "$vp" --check-overflow
 stop_app
done
