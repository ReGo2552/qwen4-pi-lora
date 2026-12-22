#!/bin/sh
set -eu
here="${VERIFY_DIR:-$(cd "$(dirname "$0")" && pwd)}"
cd "${WORKSPACE_DIR:-/workspace}"
python3 -B - "$here/private_cases.json" <<'PY_CASE'
import json,sys,subprocess
from pathlib import Path
book=json.loads(Path(sys.argv[1]).read_text(encoding="utf8"))
r=subprocess.run(['sh', 'citation_materializer.sh'],input="\n".join(json.dumps(x["input"]) for x in book),text=True,capture_output=True,timeout=15)
if r.returncode:raise SystemExit("CLI failed: "+r.stderr[-512:])
rows=[json.loads(row) for row in r.stdout.splitlines()]
assert len(rows)==len(book),"missing domain results"
for actual,case in zip(rows,book):
    if actual!=case["expected"]:raise SystemExit(case["label"]+": unexpected domain result")
PY_CASE
sh smoke-citation-materializer.sh
