def dialogue_fields(request):
    texts = []
    for line in request['lines']:
        if not line.startswith('Dialogue:'):
            continue
        payload = line.partition(':')[2]
        columns = payload.split(',')
        if len(columns)==10:
            texts.append(columns[9])
    return texts
