# dispatch-linearizer: operations sheet

## Domain contract

Build C3 method resolution for a declarative, acyclic hierarchy without importing classes. For class K, merge the linearizations of its immediate bases (in declared order) followed by the bases list. The next head must not occur in any remaining list’s tail. Inconsistent orders return null for that query only. For each query return {mro,handler}, choosing the first class in its order with a handlers entry; if none, handler is null. A leaf has just itself. Preserve query order.

## Two interfaces, one model

The input adapter in `class_precedence.py` converts a request into the internal units.
The calculation in `first_handler.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `dispatch_linearizer_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' dispatch_linearizer_examples.json | python3 -B dispatch_linearizer.py
python3 -B dispatch_linearizer.py --catalog dispatch_linearizer_examples.json --label dispatch-linearizer-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' dispatch_linearizer_examples.json | python3 -B dispatch_linearizer.py --lines
python3 -B -m unittest discover -p 'test_dispatch_linearizer_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
