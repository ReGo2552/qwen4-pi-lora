"""Input model for clade-ruler; public names are used by the local proof desk."""

import re

def prepare(request):
    toks = re.findall(r"[A-Za-z]+|[0-9]+|[(),:;]",request["tree"])
    pos = 0
    def branch():
        nonlocal pos
        token = toks[pos]
        pos += 1
        if token == "(":
            children = [branch()]
            while toks[pos] == ",":
                pos += 1
                children.append(branch())
            assert toks[pos] == ")"
            pos += 1
            name = None
        else:
            name,children = token,[]
        length = 1
        if toks[pos] == ":":
            length = int(toks[pos+1]) if name is not None else 1
            pos += 2
        return name,children,length
    return branch(), request["pairs"]
