def operands_for(items):
    def canonical(digits):
        return digits.lstrip('0') or '0'
    rows = []
    for value in items:
        if value is None:
            rows.append(None)
            continue
        i,fraction = value
        trimmed = fraction.rstrip('0')
        rows.append({'i':i,'v':len(fraction),'w':len(trimmed),
                     'f':canonical(fraction),'t':canonical(fraction)})
    return rows
