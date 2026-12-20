def compile_parts(request):
    compiled = []
    for word in request['pattern']:
        if word == '**':
            compiled.append(None)
            continue
        tokens = []
        i = 0
        while i < len(word):
            c = word[i]
            if c == '\\' and i+1 < len(word):
                i += 1
                tokens.append(('lit',word[i]))
            elif c == '*':
                tokens.append(('many',None))
            elif c == '?':
                tokens.append(('many',None))
            else:
                tokens.append(('lit',c))
            i += 1
        compiled.append(tokens)
    return compiled, request['paths']
