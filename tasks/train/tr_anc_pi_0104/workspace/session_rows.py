def session_rows(request):
    rows = []
    for line in request['text'].splitlines():
        if line.startswith('>>> '):
            rows.append(('start',line[4:]))
        elif line.startswith('... '):
            rows.append(('more',line[4:]))
        elif not line.strip():
            rows.append(('end',''))
        else:
            rows.append(('out',line))
    return rows
