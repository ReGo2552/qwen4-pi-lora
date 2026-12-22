"""Input model for spline-probe; public names are used by the local proof desk."""

from bisect import bisect_right

def prepare(request):
    p,U,P = request["p"],request["knots"],request["points"]
    frames = []
    for t in request["ticks"]:
        k = max(p,min(len(P)-1,bisect_right(U,t)))
        frames.append((k,t,P[k-p:k+1]))
    return p,U,frames
