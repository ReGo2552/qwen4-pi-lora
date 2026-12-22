"""Input model for lifting-pyramid; public names are used by the local proof desk."""

def split_level(values):
    evens = values[::2]
    odds = values[1::2]
    details = []
    for i, odd in enumerate(odds):
        right = evens[(i + 1) % len(evens)]
        details.append(odd - (evens[i] + right) // 2)
    if not details:
        return evens, details
    coarse = []
    for i, even in enumerate(evens):
        before = details[max(0, i-1)]
        after = details[min(i, len(details)-1)]
        coarse.append(even + (before+after+2)//4)
    return coarse, details

def prepare(request):
    return list(request["samples"]), int(request["levels"]), split_level
