#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
cd "${WORKSPACE_DIR:-/workspace}"
oracle="${VERIFY_DIR:-/verify}"
scratch=$(mktemp -d)
fixture=$(mktemp ./zz_wire_XXXXXXXX_test.go)
pid=''
finish() {
  if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || :; wait "$pid" 2>/dev/null || :; fi
  rm -f "$fixture"
  rm -rf "$scratch"
}
trap finish EXIT
cp "$oracle/observations_test.go" "$fixture"
go vet ./... && go test -race -timeout 10s -count=1 ./... || exit $?
node --check ui/weighing-hypotheses.mjs && node --check ui/visual-weighing-hypotheses.mjs
node ui/weighing-hypotheses.mjs --smoke
go build -o "$scratch/journal" .
for size in 1280x800 390x844; do
  : >"$scratch/port"
  ADDR=127.0.0.1:0 "$scratch/journal" >"$scratch/port" 2>"$scratch/start.err" &
  pid=$!
  for _ in {1..250}; do [[ -s "$scratch/port" ]] && break; kill -0 "$pid" || { cat "$scratch/start.err"; exit 1; }; sleep .04; done
  read -r url <"$scratch/port"
  [[ "$url" = http://127.0.0.1:* ]]
  node "${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}" --url "$url/" --spec "$oracle/client-checks.mjs" --viewports "$size" --timeout-ms 9000 --check-overflow
  kill "$pid"; wait "$pid" 2>/dev/null || :; pid=''
done
