# tangent-plate: operations sheet

## Domain contract

Project sky markers onto a planetarium’s gnomonic chart. Equatorial angles (longitude, latitude) are degrees. Form a local tangent frame with the celestial-east and north axes at center; divide east/north dot products by the forward dot product. Discard points on or behind the tangent horizon (depth <= 1e-10) as null. Rotate chart coordinates counterclockwise by turn degrees and round to six places. The origin remains at the requested center, even across the longitude seam.

## Two interfaces, one model

The input adapter in `celestial_basis.py` converts a request into the internal units.
The calculation in `camera_plane.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `tangent_plate_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' tangent_plate_examples.json | python3 -B tangent_plate.py
python3 -B tangent_plate.py --catalog tangent_plate_examples.json --label tangent-plate-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' tangent_plate_examples.json | python3 -B tangent_plate.py --lines
python3 -B -m unittest discover -p 'test_tangent_plate_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
