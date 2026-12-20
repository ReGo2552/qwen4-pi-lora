#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$WORKSPACE_DIR"
hidden=$(mktemp "./zz_eval_XXXXXXXX_test.go")
trap 'rm -f -- "$hidden"' EXIT
cp "$VERIFY_DIR/hidden_test.go" "$hidden"
export GOPROXY=off GOWORK=off
go vet ./...
go test -race -count=1 ./...
