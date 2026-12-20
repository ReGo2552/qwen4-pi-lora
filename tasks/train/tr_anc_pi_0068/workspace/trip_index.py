def trip_index(request):
    edges = {}
    for src,dst,leave,land,code in request['rides']:
        edges.setdefault(src, []).append((leave,land,dst,code))
    return (edges,request['from'],request['goal'],request['start'],
            request.get('transfer',0))
