# heap-proof: operations sheet

## Domain contract

Repair the reachability report for a toy interpreter’s heap snapshot. objects maps each existing ID to its ordinary strong outgoing IDs. Roots and strong links retain existing targets transitively; weak slots [owner,slot,target] never retain anything. An ephemeron [table,key,value] retains its existing value only if both table and key are already live. Reconsider all ephemerons and the new strong reachability until nothing changes, without bootstrapping cycles from dead keys. Return sorted live IDs and cleared slots [owner,slot] in input order for live owners whose non-null target is not live. An already empty weak slot does not count.

## Two interfaces, one model

The input adapter in `object_edges.py` converts a request into the internal units.
The calculation in `ephemeron_rounds.py` handles those units; it is called both by
the spool reader and by labelled catalog exports. Changing only the drawing
display does not correct a saved catalog entry.

## Verification from the existing project

The local catalog is `heap_proof_examples.json`. Each entry has a stable label, one input
object, and the expected JSON response. A sample can be run on its own:

```sh
jq -c '.[0].input' heap_proof_examples.json | python3 -B heap_proof.py
python3 -B heap_proof.py --catalog heap_proof_examples.json --label heap-proof-opening
```

A spool contains one input per line. Blank lines are ignored, labels in a
catalog selection are **not** deduplicated. A missing label is a usage error
and does not emit a partial selection. Results must stay JSON-compatible.

```sh
jq -c '.[].input' heap_proof_examples.json | python3 -B heap_proof.py --lines
python3 -B -m unittest discover -p 'test_heap_proof_*.py' -q
```

Use the published catalog as a regression reference; add new diagnostic
inputs separately rather than updating an expectation to accommodate a bug.
