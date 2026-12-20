#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
cd "$WORKSPACE_DIR"
cp "$VERIFY_DIR/hidden_test.go" zz_batch_hidden_test.go
trap 'rm -f -- zz_batch_hidden_test.go' EXIT
go vet ./...
go test -race -timeout 20s -count=1 ./...
