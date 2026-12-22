"""Input model for smoothing-desk; public names are used by the local proof desk."""

def prepare(request):
    pairs=sorted(request["data"]);xs=[p[0] for p in pairs]
    windows=[]
    for center in request["queries"]:
        k=xs.index(center)
        r=request["radius"]
        section=pairs[max(0,k-r):k+r]
        windows.append([(x-center,y) for x,y in section])
    return windows,request["degree"]
