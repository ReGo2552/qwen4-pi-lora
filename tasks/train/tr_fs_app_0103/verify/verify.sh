#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
v="${VERIFY_DIR:-/verify}"
cd "${WORKSPACE_DIR:-/workspace}"
scratch="$(mktemp -d)"
testfile="$(mktemp ./zz_external_XXXXXXXX_test.go)"
server_pid=""
stop_server() {
    if [[ -n "$server_pid" ]]; then
        kill "$server_pid" 2>/dev/null || true
        wait "$server_pid" 2>/dev/null || true
        server_pid=""
    fi
}
finish() { stop_server; rm -f "$testfile"; rm -rf "$scratch"; }
trap finish EXIT
cp "$v/transport_test.go" "$testfile"
go vet ./... && go test -race -timeout 10s -count=1 ./... || exit $?
node --check site/proof-registration.mjs
node site/proof-registration.mjs --smoke
go build -o "$scratch/desk" .
for size in 1280x800 390x844; do
    ADDR=127.0.0.1:0 "$scratch/desk" >"$scratch/url" 2>"$scratch/errors" &
    server_pid=$!
    for _ in {1..160}; do
        [[ -s "$scratch/url" ]] && break
        kill -0 "$server_pid" || { cat "$scratch/errors"; exit 1; }
        sleep .05
    done
    read -r url <"$scratch/url"
    [[ "$url" == http://127.0.0.1:* ]]
    node "${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}" --url "$url/" --spec "$v/session.mjs" --viewports "$size" --timeout-ms 9000 --check-overflow
    stop_server
    : > "$scratch/url"
done
