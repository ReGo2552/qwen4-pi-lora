def tile_index(request):
    words = {}
    for tile in request['tiles']:
        if tile:
            group = words.setdefault(tile[0],[])
            if tile:
                group.append(tile)
    return request['label'], words
