#!/usr/bin/env bash
set -euo pipefail

VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"

cd "${WORKSPACE_DIR}"
cp "${VERIFY_DIR}/hidden_test.go" "${WORKSPACE_DIR}/hidden_verify_test.go"
trap 'rm -f "${WORKSPACE_DIR}/hidden_verify_test.go"' EXIT

go vet ./...
go test -race -count=1 ./...
