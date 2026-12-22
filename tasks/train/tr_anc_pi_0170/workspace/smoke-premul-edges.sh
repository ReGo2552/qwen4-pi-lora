#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check reflect_coordinates.mjs && node --check premul_filter.mjs && node --check premul_edges.mjs
python3 -B -m unittest -q test_premul_edges
