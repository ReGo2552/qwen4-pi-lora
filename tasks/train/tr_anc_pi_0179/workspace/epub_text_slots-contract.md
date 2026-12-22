# epub-text-slots: operations sheet

## Domain contract

Resolve simplified EPUB-style references from the supplied tree. Even path component 2*k chooses element child k (one-based); odd 2*k+1 selects the concatenation of text siblings after exactly k element children, ignoring comment objects. An odd component must terminate the path. For each [path,offset], return the text suffix starting at that UTF-16 code-unit boundary; an empty valid slot at offset 0 returns an empty string. Return null for an invalid path, out-of-bounds offset, or an offset inside a surrogate pair. Comments do not open new text slots.

## Two interfaces, one model

The input adapter in `cfi_slots.py` converts a request into the internal units.
The calculation in `utf16_anchor.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `epub_text_slots_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' epub_text_slots_examples.json | python3 -B epub_text_slots.py
python3 -B epub_text_slots.py --catalog epub_text_slots_examples.json --label epub-text-slots-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' epub_text_slots_examples.json | python3 -B epub_text_slots.py --lines
python3 -B -m unittest discover -p 'test_epub_text_slots_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
