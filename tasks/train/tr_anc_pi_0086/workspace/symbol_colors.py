def symbol_colors(request):
    table = {}
    for symbol,color in request['palette']:
        key = symbol.strip()
        table[key] = None if color.casefold()=='none' else color
    return request['cpp'],table,request['rows'],request['fallback']
