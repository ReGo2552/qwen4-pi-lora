"""Input model for ephemeris-strip; public names are used by the local proof desk."""

def prepare(request):
    at={}
    for t,pos,velocity in request["knots"]:
        at[t]=(pos,velocity)
    return [(t,*at[t]) for t in sorted(at,reverse=True)],request["t"]
