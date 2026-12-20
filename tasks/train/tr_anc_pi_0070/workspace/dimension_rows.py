def dimension_rows(request):
    width = len(request['columns'])
    rows = []
    for values,amount in request['rows']:
        if len(values)!=width:
            raise ValueError('dimension count does not match columns')
        keys = tuple(x if x is not None else '' for x in values)
        rows.append((keys,amount))
    return width,rows
