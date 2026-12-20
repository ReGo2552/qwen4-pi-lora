import tokenize


def statement_ranges(rows):
    result = []
    start = end = None
    for kind,a,b in rows:
        if kind == tokenize.NL: kind = tokenize.NEWLINE
        if kind == tokenize.NEWLINE:
            if start is not None:
                result.append([start,end])
            start = end = None
        else:
            if start is None: start = a
            end = b
    if start is not None: result.append([start,end])
    return result
