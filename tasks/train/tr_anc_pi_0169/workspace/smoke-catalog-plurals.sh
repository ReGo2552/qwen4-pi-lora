#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check exact_keys.mjs && node --check adjusted_text.mjs && node --check catalog_plurals.mjs
python3 -B -m unittest -q test_catalog_plurals
