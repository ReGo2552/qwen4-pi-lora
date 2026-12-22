#!/bin/sh
set -eu
cd "$(dirname "$0")"
jq -e 'type == "array" and length > 0' editor_layers_regressions.json >/dev/null
python3 -B -m unittest -q test_editor_layers
