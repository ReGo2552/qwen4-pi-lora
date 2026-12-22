# lifting-pyramid: operations sheet

## Domain contract

The audio editor exports a multilevel reversible integer lifting pyramid. Split evens from odds at each level. Predict each odd from floor of the mean of neighbouring evens, reflecting by repeating the nearest even at an edge. Update each even by floor((left_detail+right_detail+2)/4), again repeating edge details. Stop at a singleton or requested levels. Return coarse samples plus detail bands in reconstruction order (coarsest first); never clip negative coefficients. Fix the edge handling and the order used to build the catalog.

## Two interfaces, one model

The input adapter in `polyphase_pairs.py` converts a request into the internal units.
The calculation in `level_bands.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `lifting_pyramid_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' lifting_pyramid_examples.json | python3 -B lifting_pyramid.py
python3 -B lifting_pyramid.py --catalog lifting_pyramid_examples.json --label lifting-pyramid-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' lifting_pyramid_examples.json | python3 -B lifting_pyramid.py --lines
python3 -B -m unittest discover -p 'test_lifting_pyramid_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.

## --interleave

The --interleave view lays out the transform in the original sample-index lattice: at each scale detail coefficients occupy odd offsets, and the final lowpass occupies the remaining slots. Do not concatenate the bands.
