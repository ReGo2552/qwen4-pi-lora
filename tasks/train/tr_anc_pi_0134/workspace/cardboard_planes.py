"""Input model for diorama-painter; public names are used by the local proof desk."""

def prepare(request):
    ranked={}
    eye=request["eye"]
    for name,(axis,cut,lo,hi) in request["nodes"].items():
        value = eye[0]
        ranked[name] = (hi,lo) if value<cut else (lo,hi)
    return request["root"],ranked,set(request.get("hidden",[]))
