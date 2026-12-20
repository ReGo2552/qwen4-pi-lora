import re


def desk_lines(request):
    result = []
    for line in request['lines']:
        code = line
        tokens = [int(s) if re.fullmatch(r'[+-]?\d+',s) else s for s in code.split()]
        result.append(tokens)
    return result
