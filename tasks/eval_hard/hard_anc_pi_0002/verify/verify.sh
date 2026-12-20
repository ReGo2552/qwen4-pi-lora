#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}" # no browser needed
export GOPROXY=off GOWORK=off
cd "$WORKSPACE_DIR"
hidden=$(mktemp "./zz_eval_XXXXXXXX_test.go")
trap 'rm -f -- "$hidden"' EXIT
cp "$VERIFY_DIR/hidden_test.go" "$hidden"
go test -race -timeout 20s -count=1 ./...
# Multi-piece coordinates are expressed in the output clock in the CLI too.
doc='{"version":1,"track":{"length":7,"cues":[{"id":"x","window":{"start":0,"end":7},"text":"one","speaker":"A"}],"chapters":[]},"cuts":[{"start":2,"end":5}],"rate":{"num":25,"den":1}}'
printf '%s' "$doc" | go run ./cmd/captions -op render | node -e 'const a=JSON.parse(require("fs").readFileSync(0,"utf8"));require("assert/strict").deepEqual(a.captions.map(v=>[v.part,v.window.start,v.window.end]),[[1,0,2],[2,2,4]]);'
