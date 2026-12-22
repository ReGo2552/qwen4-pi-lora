#!/bin/sh
set -eu
cd "$(dirname "$0")"
jq -e 'type == "array" and length > 0' stage_mode_index_regressions.json >/dev/null
python3 -B -m unittest -q test_stage_mode_index
