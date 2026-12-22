#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
cd "${WORKSPACE_DIR:-/workspace}"
cp "${VERIFY_DIR:-/verify}/sealed_test.go" zz_doubletraces_acceptance_test.go
trap 'rm -f -- zz_doubletraces_acceptance_test.go' EXIT
go vet ./... && go test -race -timeout 10s -count=1 ./...
