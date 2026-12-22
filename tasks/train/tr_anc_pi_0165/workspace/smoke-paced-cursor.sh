#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check metric_lengths.mjs && node --check distance_cursor.mjs && node --check paced_cursor.mjs
python3 -B -m unittest -q test_paced_cursor
