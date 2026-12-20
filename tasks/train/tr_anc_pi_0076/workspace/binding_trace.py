def binding_trace(events):
    scopes = [{}]
    serial = 0
    trace = []
    for cmd,name in events:
        if cmd == 'open':
            scopes.append({})
        elif cmd == 'close':
            if len(scopes)>1:
                scopes.pop()
        elif cmd == 'let':
            if not any(name in scope for scope in scopes):
                serial += 1
                scopes[-1][name] = serial
        else:
            match = next((scope[name] for scope in scopes if name in scope),None)
            trace.append([name,match])
    return trace
