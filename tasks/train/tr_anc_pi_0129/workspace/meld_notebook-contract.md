# meld-notebook: operations sheet

## Domain contract

Validate a fourteen-tile teaching hand (suits a,b,c; ranks 1–9). Report every distinct choice for the pair that leaves exactly four melds. A meld is three identical tiles or three consecutive ranks in one suit; use every supplied copy exactly once. Input is a teaching multiset and may contain more than four copies of a kind. Return qualifying pair names in suit/rank order, not decompositions. Preserve duplicate counts and try alternative triplet/run partitions when both apply.

## Two interfaces, one model

The input adapter in `tile_multiset.py` converts a request into the internal units.
The calculation in `meld_search.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `meld_notebook_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' meld_notebook_examples.json | python3 -B meld_notebook.py
python3 -B meld_notebook.py --catalog meld_notebook_examples.json --label meld-notebook-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' meld_notebook_examples.json | python3 -B meld_notebook.py --lines
python3 -B -m unittest discover -p 'test_meld_notebook_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
