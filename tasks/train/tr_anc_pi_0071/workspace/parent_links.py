def parent_links(request):
    edges = {}
    for child,parent in request['parents']:
        links = edges.setdefault(child,set())
        edges[child] = {parent}
    return edges, request['query']
