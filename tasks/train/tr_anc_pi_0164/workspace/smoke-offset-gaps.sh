#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check spaced_keyframes.mjs && node --check sample_side.mjs && node --check offset_gaps.mjs
python3 -B -m unittest -q test_offset_gaps
