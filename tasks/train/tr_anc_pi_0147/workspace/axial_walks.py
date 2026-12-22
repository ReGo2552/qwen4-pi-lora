"""Input model for hex-floor-log; public names are used by the local proof desk."""

VECTORS={"e":(1,0),"w":(-1,0),"ne":(1,-1),"nw":(0,-1),"se":(0,1),"sw":(-1,1)}

def prepare(request):
    dark=set()
    for path in request["routes"]:
        q=r=0
        for direction in path:
            a,b=VECTORS[direction];q+=a;r+=b
        dark.add((q,r))
    return dark,request["days"],tuple(VECTORS.values())
