# relief-peaks: operations sheet

## Domain contract

An artist needs topographic prominence labels on a miniature relief. Join equal-height cells by 4-neighbour adjacency into plateaus. A plateau is a summit iff none of its adjacent cells is higher; its ID is the lexicographically smallest [row,col] in it. For each summit find the highest possible bottleneck level on any path to a strictly higher cell, falling back to floor if there is none. Report [row,col,height,saddle,prominence] sorted by summit ID. Equal-height summits are not higher destinations.

## Two interfaces, one model

The input adapter in `height_plateaus.py` converts a request into the internal units.
The calculation in `summit_prominence.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `relief_peaks_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' relief_peaks_examples.json | python3 -B relief_peaks.py
python3 -B relief_peaks.py --catalog relief_peaks_examples.json --label relief-peaks-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' relief_peaks_examples.json | python3 -B relief_peaks.py --lines
python3 -B -m unittest discover -p 'test_relief_peaks_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
