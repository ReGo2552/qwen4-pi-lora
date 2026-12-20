def pair_priority(request):
    ranks = {}
    for i,pair in enumerate(request['merges']):
        ranks[tuple(pair)] = i
    return ranks, request['words']
