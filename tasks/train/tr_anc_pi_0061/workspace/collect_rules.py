def collect_rules(request):
    by_name = {}
    for symbol, body in request['rules']:
        alternatives = by_name.setdefault(symbol, [])
        alternatives[:] = [tuple(body)]
    return by_name, request['queries']
