"""Input model for quadrant-brush; public names are used by the local proof desk."""

def prepare(request):
    changes=[]
    for path,tint in request["ops"]:
        if path:changes.append((tuple(path),tint))
    return request["tree"],changes
