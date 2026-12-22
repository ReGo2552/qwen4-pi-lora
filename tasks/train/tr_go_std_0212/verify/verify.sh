#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
cd "${WORKSPACE_DIR:-/workspace}"
name=zz_double_height_cells_oracle_test.go
cp "${VERIFY_DIR:-/verify}/oracle_test.go" "$name"
trap 'rm -f -- "$name"' EXIT
go vet ./... && go test -race -timeout 10s -count=1 ./...
