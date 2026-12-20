#!/usr/bin/env bash
set -euo pipefail
readonly here="${VERIFY_DIR:-$(cd "$(dirname "$0")" && pwd)}"
cd "${WORKSPACE_DIR:-/workspace}"
python3 -B - "$here/checks.json" <<'PYTEST'
import json,sys,subprocess
rows = json.load(open(sys.argv[1], encoding='utf-8'))
payload = ''.join(json.dumps(r['request'],ensure_ascii=False)+'\n' for r in rows)
proc = subprocess.run([sys.executable,'-B','example_transcript.py','--lines'], input=payload, text=True, capture_output=True, timeout=12)
if proc.returncode:
    raise SystemExit('example_transcript.py failed: '+proc.stderr[-1024:])
received = [json.loads(line) for line in proc.stdout.splitlines()]
assert len(received) == len(rows), 'wrong number of result rows'
for got,row in zip(received,rows):
    assert got == row['want'], f"{row['name']}: got {got!r} instead of {row['want']!r}"
PYTEST
python3 -B -m unittest -q test_example_transcript.py test_example_transcript_laws.py
