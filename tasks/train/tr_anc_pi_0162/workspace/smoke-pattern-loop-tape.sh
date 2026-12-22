#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check effect_bytes.mjs && node --check tracker_clock.mjs && node --check pattern_loop_tape.mjs
python3 -B -m unittest -q test_pattern_loop_tape
