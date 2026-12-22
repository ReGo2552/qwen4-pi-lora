"""Run dispatch-linearizer from a JSON document, a spool, or a labelled catalog."""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from class_precedence import prepare
from first_handler import analyze


def dispatch_linearizer(request):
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


def main(argv=None, source=None, destination=None, diagnostics=None):
    if source is None:
        source = sys.stdin
    if destination is None:
        destination = sys.stdout
    if diagnostics is None:
        diagnostics = sys.stderr
    options = argparse.ArgumentParser(prog="dispatch-linearizer")
    modes = options.add_mutually_exclusive_group()
    modes.add_argument("--lines", action="store_true", help="JSON per physical line")
    modes.add_argument("--catalog", type=Path, help="read a labelled collection")
    options.add_argument("--label", action="append", help="select from the catalog in this order")
    args = options.parse_args(argv)
    try:
        if args.catalog is not None:
            rows = [
                {"label": label, "result": dispatch_linearizer(item)}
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
                    dump(dispatch_linearizer(value), destination)
                except (ValueError, KeyError, TypeError) as exc:
                    raise ValueError(f"line {number}: {exc}") from exc
        else:
            dump(dispatch_linearizer(json.load(source)), destination)
    except (OSError, ValueError, TypeError, KeyError) as exc:
        print(str(exc), file=diagnostics)
        return 2
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
