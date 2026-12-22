#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check vowel_centers.mjs && node --check onset_split.mjs && node --check onset_slices.mjs
python3 -B -m unittest -q test_onset_slices
