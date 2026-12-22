#!/bin/sh
set -eu
here="${VERIFY_DIR:-$(cd "$(dirname "$0")" && pwd)}"
cd "${WORKSPACE_DIR:-/workspace}"
python3 -B - "$here/oracle.json" <<'PY_CHECK'
import json,subprocess,sys
from pathlib import Path

book = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
inputs = "\n".join(json.dumps(row["input"]) for row in book)
run = subprocess.run([sys.executable, "-B", "dispatch_linearizer.py", "--lines"],
                     input=inputs, text=True, capture_output=True, timeout=14)
if run.returncode:
    raise SystemExit("CLI failed: " + run.stderr[-512:])
actual = [json.loads(line) for line in run.stdout.splitlines()]
assert len(actual) == len(book), "wrong number of results"
for got, row in zip(actual, book):
    if got != row["expected"]:
        raise SystemExit(row["label"] + ": unexpected domain result")
PY_CHECK
python3 -B -m unittest discover -p 'test_dispatch_linearizer_*.py' -q
