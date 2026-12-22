"""Input model for domino-proofline; public names are used by the local proof desk."""

def prepare(request):
    incident={}
    for label,a,b in request["tiles"]:
        incident.setdefault(a,[]).append((label,b))
        if a!=b:
            incident.setdefault(b,[])
    for options in incident.values():
        options.sort()
    return request["start"],incident,len(request["tiles"])
