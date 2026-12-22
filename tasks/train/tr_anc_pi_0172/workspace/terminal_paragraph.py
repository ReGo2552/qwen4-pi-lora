"""Input model for trailer-tail; public names are used by the local proof desk."""

import re

def prepare(request):
    end=request["message"].rstrip("\n").splitlines()
    while end and not end[-1].strip():end.pop()
    start=len(end)
    while start and end[start-1].strip():start-=1
    fields=[]
    for line in end[start:]:
        if line.startswith((" ","\t")):
            if not fields:return [],request["keys"]
            fields[-1][1]=line.strip()
        else:
            m=re.fullmatch(r"([A-Za-z0-9-]+):[ \t]*(.*)",line)
            if not m:return [],request["keys"]
            fields.append([m.group(1).lower(),m.group(2).strip()])
    return fields,request["keys"]
