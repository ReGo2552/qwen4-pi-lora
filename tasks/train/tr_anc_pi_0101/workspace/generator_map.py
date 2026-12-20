"""Command-line interface for generator_map. Reads JSON from standard input.

The default command processes one request. `--lines` accepts a sequence of
independent JSON requests, one per line; it keeps valid results before a bad
line and reports its physical line number to stderr. With `--pretty` the
single-request form uses indented output. Both modes are usable without a
shell by calling the stream adapter directly.
"""
from __future__ import annotations

import argparse
import json
import sys
from typing import TextIO

from source_scopes import source_scopes
from function_kinds import function_kinds


def resolve(request):
    """Adapt one JSON request to the generator_map domain and build its report."""
    if not isinstance(request, dict):
        raise ValueError('a request must be a JSON object')
    return function_kinds(source_scopes(request))


def emit(value, sink: TextIO, pretty: bool = False) -> None:
    """Write exactly one complete JSON value, without escaping non-ASCII text."""
    options = {'ensure_ascii': False, 'allow_nan': False}
    if pretty:
        options['indent'] = 2
    else:
        options['separators'] = (',', ':')
    sink.write(json.dumps(value, **options))
    sink.write('\n')


def dispatch(source: TextIO, sink: TextIO, *, lines=False, pretty=False) -> None:
    if not lines:
        item = json.load(source)
        emit(resolve(item), sink, pretty)
        return
    if pretty:
        raise ValueError('pretty output is not available in line mode')
    for line_no, text in enumerate(source, 1):
        if not text.strip():
            continue
        try:
            item = json.loads(text)
            result = resolve(item)
        except (KeyError, TypeError, ValueError, IndexError) as exc:
            raise ValueError(f'line {line_no}: {exc}') from exc
        emit(result, sink)


def main(argv=None, *, source=None, sink=None, errors=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument('--lines', action='store_true', help='one request per line')
    modes.add_argument('--pretty', action='store_true', help='indent a single report')
    args = parser.parse_args(argv)
    source = sys.stdin if source is None else source
    sink = sys.stdout if sink is None else sink
    errors = sys.stderr if errors is None else errors
    try:
        dispatch(source, sink, lines=args.lines, pretty=args.pretty)
    except (ValueError, KeyError, TypeError, IndexError) as problem:
        print(f'generator_map: {problem}', file=errors)
        return 2
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
