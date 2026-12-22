#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check way_links.mjs && node --check canonical_loops.mjs && node --check ring_stitch.mjs
python3 -B -m unittest -q test_ring_stitch
