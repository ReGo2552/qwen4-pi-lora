#!/usr/bin/env bash
set -euo pipefail
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
cd "$WORKSPACE_DIR"
casefile=$(mktemp "$PWD/verify_case_XXXXXXXX_test.go")
trap 'rm -f -- "$casefile"' EXIT
cp -- "$VERIFY_DIR/hidden_test.go" "$casefile"
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
go vet ./...
go test -race -count=1 -timeout=30s ./...
