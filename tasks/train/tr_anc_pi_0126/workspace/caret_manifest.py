"""Domain calculation for tabstop-proof; the caller owns the input document."""

def analyze(model):
    tokens, defaults = model
    parts, ranges, cursor = [], {}, None
    width = 0
    for kind, key, _ in tokens:
        if kind == "literal":
            text = key
        elif key == 0:
            cursor = width
            continue
        else:
            text = defaults.get(key,"")
            ranges[key] = [[width,width+len(text)]]
        parts.append(text)
        width += len(text)
    return {"text":"".join(parts),"caret":width if cursor is None else cursor,
            "stops":[[k,ranges[k]] for k in sorted(ranges)]}
