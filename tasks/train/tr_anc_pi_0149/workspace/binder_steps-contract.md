# binder-steps: operations sheet

## Domain contract

The expression notebook uses de Bruijn bound indices: ["v",0] denotes the nearest binder, ["f",name] a free label, ["l",body] an abstraction, ["a",left,right] an application. Input indices may refer to a surrounding notebook outside the term. Produce a trace of at most limit beta steps in leftmost outermost order, descending under binders if no earlier redex exists. Substitute without capturing surrounding references and lower indices above a removed binder. Return the initial term and each new term plus a complete flag indicating no remaining step, even if limit was exactly reached.

## Two interfaces, one model

The input adapter in `scoped_substitute.py` converts a request into the internal units.
The calculation in `normal_order.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `binder_steps_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' binder_steps_examples.json | python3 -B binder_steps.py
python3 -B binder_steps.py --catalog binder_steps_examples.json --label binder-steps-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' binder_steps_examples.json | python3 -B binder_steps.py --lines
python3 -B -m unittest discover -p 'test_binder_steps_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
