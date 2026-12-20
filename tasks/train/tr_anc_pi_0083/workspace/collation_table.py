def collation_table(request):
    tokens = {}
    for rank,display in enumerate(request['alphabet']):
        token = display.casefold()
        if token:
            tokens.setdefault(token,rank)
    groups = {}
    for token,rank in tokens.items():
        groups.setdefault(token[0],[]).append((token,rank))
    for group in groups.values():
        group.sort(key=lambda pair: len(pair[0]))
    return groups,request['entries']
