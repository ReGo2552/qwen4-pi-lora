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
# The user's real stdin/stdout route must keep v1 and v2 compatible.
doc='{"version":1,"entries":[{"number":"x","title":"A","year":12}],"links":[{"from":"x","to":"x","kind":"same"}]}'
moved=$(printf '%s' "$doc" | go run ./cmd/archive -op refile -shelf main -number x -to-shelf annex -to-number p)
printf '%s' "$moved" | go run ./cmd/archive -op summary | node -e 'const a=JSON.parse(require("fs").readFileSync(0,"utf8")); require("assert/strict").deepEqual(a,[{Shelf:"annex",Entries:1,Incoming:1,Outgoing:1,Earliest:12,Latest:12}]);'
