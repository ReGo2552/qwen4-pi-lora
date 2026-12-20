def outline_rows(request):
    result = []
    for text in request['lines']:
        if not text.strip(): continue
        depth = int(text.startswith('\t'))
        result.append((depth,text.lstrip('\t').rstrip()))
    return result
