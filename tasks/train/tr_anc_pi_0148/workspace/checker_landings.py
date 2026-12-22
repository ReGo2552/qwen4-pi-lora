"""Input model for jump-notation; public names are used by the local proof desk."""

def prepare(request):
    n=request["n"]
    walls=set(map(tuple,request.get("blocked",[])))
    start=tuple(request["piece"])
    hops={}
    for y in range(n):
        for x in range(n):
            steps=[]
            for dy,dx in ((-1,-1),(-1,1)):
                mid=(y+dy,x+dx);land=(y+2*dy,x+2*dx)
                if 0<=land[0]<n and 0<=land[1]<n and land not in walls:
                    steps.append((mid,land))
            hops[y,x]=steps
    return start,set(map(tuple,request["opponents"])),hops
