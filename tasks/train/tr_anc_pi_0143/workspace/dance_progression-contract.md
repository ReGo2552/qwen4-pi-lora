# dance-progression: operations sheet

## Domain contract

Repair the printed rehearsal formation. lines gives two dancers per cross-set, from the caller to the far end. pass pairs adjacent rows (0,1),(2,3),… on the first pass, then (1,2),(3,4),… on the next; exchange their entire rows and alternate the starting parity only for pass. Unpaired rows wait. wheel rotates just the left column one row toward the caller, with wrap; return does the inverse. swap exchanges left/right within each row; trade reverses row order without reversing the two dancers. Return final rows plus lead’s [row,column] before the calls and after each call.

## Two interfaces, one model

The input adapter in `paired_lines.py` converts a request into the internal units.
The calculation in `contra_calls.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `dance_progression_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' dance_progression_examples.json | python3 -B dance_progression.py
python3 -B dance_progression.py --catalog dance_progression_examples.json --label dance-progression-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' dance_progression_examples.json | python3 -B dance_progression.py --lines
python3 -B -m unittest discover -p 'test_dance_progression_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
