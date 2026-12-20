#!/usr/bin/env bash
set -euo pipefail

VERIFY_DIR="${VERIFY_DIR:-/verify}"
WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"

cd "${WORKSPACE_DIR}"
node --check static/app.js

cp "${VERIFY_DIR}/hidden_test.go" "${WORKSPACE_DIR}/hidden_verify_test.go"
SERVER_PID=""
cleanup() {
  if [[ -n "${SERVER_PID}" ]]; then
    kill "${SERVER_PID}" 2>/dev/null || true
    wait "${SERVER_PID}" 2>/dev/null || true
  fi
  rm -f "${WORKSPACE_DIR}/hidden_verify_test.go" /tmp/notesapp_bin
}
trap cleanup EXIT

go vet ./...
go test -race -count=1 ./...
go build -o /tmp/notesapp_bin .

ADDR="127.0.0.1:18765" /tmp/notesapp_bin >/tmp/notesapp.log 2>&1 &
SERVER_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS http://127.0.0.1:18765/api/notes >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done

node "${VERIFY_WEB}" --url "http://127.0.0.1:18765/" --spec "${VERIFY_DIR}/web_checks.mjs" --viewports "1280x800,390x844" --check-overflow
