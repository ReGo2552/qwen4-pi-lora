# tabstop-proof: operations sheet

## Domain contract

Repair the single-line editor template proof. Recognise $n and ${n:default} (plain text; no nesting). A backslash quotes the following character. For each positive stop use an explicit value if present, otherwise the first declared default, including defaults appearing after a bare reference. All mirrors for a stop share its text. $0 inserts nothing and marks the terminal caret (if absent use end of text). Return text, caret and selection ranges [start,end] in Unicode code points grouped by ascending numeric stop, including empty ranges.

## Two interfaces, one model

The input adapter in `snippet_tokens.py` converts a request into the internal units.
The calculation in `caret_manifest.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `tabstop_proof_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' tabstop_proof_examples.json | python3 -B tabstop_proof.py
python3 -B tabstop_proof.py --catalog tabstop_proof_examples.json --label tabstop-proof-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' tabstop_proof_examples.json | python3 -B tabstop_proof.py --lines
python3 -B -m unittest discover -p 'test_tabstop_proof_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
