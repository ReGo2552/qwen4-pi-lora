"""Input model for hinted-hand; public names are used by the local proof desk."""

def prepare(request):
    stock={(c,r):n for c,r,n in request["stock"]}
    slots=[set(stock) for _ in range(request["size"])]
    for feature,value,indexes in request["hints"]:
        col=0 if feature=="color" else 1
        for i,kinds in enumerate(slots):
            slots[i]={k for k in kinds if (i not in indexes or k[col]==value)}
    return stock,slots
