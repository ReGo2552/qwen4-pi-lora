#!/bin/sh
set -eu
cd "$(dirname "$0")"
node --check minute_rollover.mjs && node --check sheet_epoch.mjs && node --check serial_calendar.mjs
python3 -B -m unittest -q test_serial_calendar
