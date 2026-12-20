def distance_book(request):
    distances = {}
    for a,b,v in request['distances']:
        key = (a,b)
        distances[key] = v
    groups = [(label,) for label in sorted(request['items'])]
    return groups, distances
