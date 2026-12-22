"""Input model for tabstop-proof; public names are used by the local proof desk."""

import re

def prepare(request):
    source = request["snippet"]
    tokens = []
    pos = 0
    while pos < len(source):
        if source[pos] == "\\" and pos+1 < len(source):
            tokens.append(("literal",source[pos+1],None))
            pos += 2
            continue
        match = re.match(r"\$\{(\d+):([^}]*)\}|\$(\d+)", source[pos:])
        if match:
            a, default, b = match.groups()
            tokens.append(("stop", int(a or b), default))
            pos += match.end()
        else:
            tokens.append(("literal",source[pos],None))
            pos += 1
    defaults = {}
    for kind,key,value in tokens:
        if kind == "stop" and value is not None:
            defaults.setdefault(key,"")
    for k,v in request.get("values",{}).items():
        defaults[int(k)] = v
    return tokens,defaults
