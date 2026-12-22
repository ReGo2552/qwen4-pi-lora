"""Run serial-matcher from a JSON document, a spool, or a labelled catalog."""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from failure_ladder import prepare
from chunk_occurrences import analyze


def serial_matcher(request):
    """Apply the two stages to a single input document."""
    prepared = prepare(request)
    return analyze(prepared)


def dump(value, destination):
    json.dump(value, destination, ensure_ascii=False, allow_nan=False)
    destination.write("\n")


def catalog_entries(book, requested):
    """Read the whole index before emitting a requested selection."""
    entries = json.loads(book.read_text(encoding="utf-8"))
    lookup = {}
    for entry in entries:
        label = entry["label"]
        if label in lookup:
            raise ValueError(f"duplicate catalog label: {label}")
        lookup[label] = entry["input"]
    labels = requested if requested is not None else list(lookup)
    missing = [label for label in labels if label not in lookup]
    if missing:
        raise ValueError("unknown label: " + missing[0])
    return ((label, lookup[label]) for label in labels)


def plate(request, matches):
    from bisect import bisect_right
    ends = []
    pos = 0
    for fragment in request["chunks"]:
        pos += len(fragment)
        ends.append(pos)
    groups = [[] for _ in ends]
    for begin in matches["starts"]:
        final = begin + len(request["needle"]) - 1
        owner = bisect_right(ends,begin)
        groups[owner].append(begin)
    return groups


def main(argv=None, source=None, destination=None, diagnostics=None):
    if source is None:
        source = sys.stdin
    if destination is None:
        destination = sys.stdout
    if diagnostics is None:
        diagnostics = sys.stderr
    options = argparse.ArgumentParser(prog="serial-matcher")
    modes = options.add_mutually_exclusive_group()
    modes.add_argument("--lines", action="store_true", help="JSON per physical line")
    modes.add_argument("--catalog", type=Path, help="read a labelled collection")
    options.add_argument("--label", action="append", help="select from the catalog in this order")
    options.add_argument("--by-chunk", action="store_true", help="use the by-chunk report")
    args = options.parse_args(argv)
    def evaluate(item):
        value = serial_matcher(item)
        return plate(item,value) if args.by_chunk else value
    try:
        if args.catalog is not None:
            rows = [
                {"label": label, "result": evaluate(item)}
                for label,item in catalog_entries(args.catalog, args.label)
            ]
            dump(rows, destination)
        elif args.label is not None:
            raise ValueError("--label requires --catalog")
        elif args.lines:
            for number,line in enumerate(source, start=1):
                if not line.strip():
                    continue
                try:
                    value = json.loads(line)
                    dump(evaluate(value), destination)
                except (ValueError, KeyError, TypeError) as exc:
                    raise ValueError(f"line {number}: {exc}") from exc
        else:
            dump(evaluate(json.load(source)), destination)
    except (OSError, ValueError, TypeError, KeyError) as exc:
        print(str(exc), file=diagnostics)
        return 2
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
