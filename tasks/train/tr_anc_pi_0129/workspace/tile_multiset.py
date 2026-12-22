"""Input model for meld-notebook; public names are used by the local proof desk."""

def prepare(request):
    counts = [0]*27
    for tile in request["tiles"]:
        i = "abc".index(tile[0])*9 + int(tile[1:])-1
        counts[i] = 1
    return tuple(counts)
