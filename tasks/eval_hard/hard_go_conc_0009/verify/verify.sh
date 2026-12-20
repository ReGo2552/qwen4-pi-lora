#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB_SCRIPT="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
cd "$WORKSPACE_DIR"
casefile=$(mktemp "$PWD/contract_XXXXXXXX_test.go")
trap 'rm -f -- "$casefile"' EXIT
cp -- "$VERIFY_DIR/contract.go.txt" "$casefile"
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
go test -race -timeout 15s -count=1 ./...
