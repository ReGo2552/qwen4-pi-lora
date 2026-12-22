# trailer-tail: operations sheet

## Domain contract

Read the final trailer paragraph of a supplied local commit message. Earlier paragraphs are body text even when they look like trailers. In the last nonempty paragraph, a token of ASCII letters/digits/hyphens plus colon starts a field; an indented continuation extends that field with a single space and stripped text. If there is a non-trailer or an orphan continuation in this paragraph, it contributes no trailers. For each requested key return its case-insensitive ordered values, retaining repeated fields. No Git writes or network are needed.

## Two interfaces, one model

The input adapter in `terminal_paragraph.py` converts a request into the internal units.
The calculation in `folded_values.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `trailer_tail_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' trailer_tail_examples.json | python3 -B trailer_tail.py
python3 -B trailer_tail.py --catalog trailer_tail_examples.json --label trailer-tail-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' trailer_tail_examples.json | python3 -B trailer_tail.py --lines
python3 -B -m unittest discover -p 'test_trailer_tail_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
