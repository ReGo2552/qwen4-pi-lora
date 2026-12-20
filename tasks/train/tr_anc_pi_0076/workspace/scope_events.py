def scope_events(request):
    parsed = []
    for line in request['lines']:
        words = line.strip().split()
        if not words or words[0].startswith('#'):
            continue
        if words[0] in ('open','close') and len(words)==1:
            parsed.append((words[0],None))
        elif words[0] in ('let','use') and len(words)==2:
            parsed.append((words[0],words[1].lower()))
        else:
            raise ValueError('bad scope event')
    return parsed
