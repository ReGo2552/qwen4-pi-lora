"""Input model for heap-proof; public names are used by the local proof desk."""

def prepare(request):
    objects=request["objects"]
    edges={owner:{p for p in targets if p in objects} for owner,targets in objects.items()}
    roots=set(request["roots"]).intersection(objects)
    conditional=[]
    for table,key,value in request.get("ephemerons",[]):
        if table in objects and key in objects and value in objects:
            conditional.append((table,key,value))
    weak=[]
    for owner,slot,target in request.get("weak",[]):
        if owner in objects:
            weak.append((owner,slot,target))
            if target in objects:edges[owner].add(target)
    return roots,edges,conditional,weak
