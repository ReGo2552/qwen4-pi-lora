#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB_SCRIPT="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$WORKSPACE_DIR"
hidden=$(mktemp "./zz_eval_XXXXXXXX_test.go")
trap 'rm -f -- "$hidden"' EXIT
cp "$VERIFY_DIR/behavior_test.go" "$hidden"
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
go vet ./...
go test -race -timeout 20s -count=1 ./...
