"""Input model for gesture-lattice; public names are used by the local proof desk."""

def prepare(request):
    arcs = {}
    for frm,to,w in request["arcs"]:
        key = (to,frm)
        if key not in arcs or arcs[key]<w:
            arcs[key]=w
    return sorted(request["states"]), request["start"], arcs, request["emit"]
