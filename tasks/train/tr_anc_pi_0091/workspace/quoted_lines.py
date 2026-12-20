def quoted_lines(request):
    rows = []
    for text in request['lines']:
        depth = len(text)-len(text.lstrip('>'))
        body = text[depth:]
        body = body.lstrip(' ')
        rows.append((depth,body))
    return rows,request['delsp']
