import re


def decimal_lexemes(request):
    parsed = []
    for value in request['samples']:
        m = re.fullmatch(r'[+-]?([0-9]+)(?:\.([0-9]+))?',value)
        if not m:
            parsed.append(None)
            continue
        i = m[1].lstrip('0') or '0'
        fraction = (m[2] or '').rstrip('0')
        parsed.append((i,fraction))
    return parsed
