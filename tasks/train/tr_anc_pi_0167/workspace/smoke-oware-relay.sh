#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check house_walk.mjs && node --check harvest_verdict.mjs && node --check oware_relay.mjs
python3 -B -m unittest -q test_oware_relay
