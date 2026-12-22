# gesture-lattice: operations sheet

## Domain contract

Repair the label decoder for drawing gestures. start[state] is a log-score before the first observation; each emit row contributes the chosen state’s score. A transition is allowed only if its directed arc exists (for repeated arcs keep the maximum weight). Maximise the total score; break ties by the lexicographically smallest complete state sequence, not by the last state. Empty observation list gives [0,[]]; unreachable sequence gives null. Export [score,path].

## Two interfaces, one model

The input adapter in `transition_rows.py` converts a request into the internal units.
The calculation in `viterbi_path.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `gesture_lattice_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' gesture_lattice_examples.json | python3 -B gesture_lattice.py
python3 -B gesture_lattice.py --catalog gesture_lattice_examples.json --label gesture-lattice-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' gesture_lattice_examples.json | python3 -B gesture_lattice.py --lines
python3 -B -m unittest discover -p 'test_gesture_lattice_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.

## --state-runs

For --state-runs, replace a winning path with its maximal adjacent runs [state,begin,end) (one row formatted [state,begin,end] per run). Keep null for unreachable observations and [] for an empty path.
