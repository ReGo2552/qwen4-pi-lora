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
# Loading a saved undo position through stdin must not silently redo the tail.
doc='{"version":1,"initial":[{"id":"A","label":"A","capacity":3,"stock":{"box":3}},{"id":"B","label":"B","capacity":3,"stock":{}}],"tickets":[{"id":"move","legs":[{"from":"A","to":"B","item":"box","units":1}]}],"cursor":0}'
printf '%s' "$doc" | go run ./cmd/racks -op list | node -e 'const a=JSON.parse(require("fs").readFileSync(0,"utf8"));require("assert/strict").deepEqual(a,[{rack:"A",item:"box",units:3}]);'
