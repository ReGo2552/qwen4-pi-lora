"""Input model for monotone-blocks; public names are used by the local proof desk."""

def prepare(request):
    points = {}
    for x,y,w in request["rows"]:
        total, weight = points.get(x,(0,0))
        points[x] = (y*w, w)
    return [(x,x,*points[x]) for x in sorted(points)], request["decreasing"]
