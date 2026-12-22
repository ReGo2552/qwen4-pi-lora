#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check arc_radii.mjs && node --check arc_centers.mjs && node --check elliptical_handles.mjs
python3 -B -m unittest -q test_elliptical_handles
