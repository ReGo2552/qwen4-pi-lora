"""Input model for dance-progression; public names are used by the local proof desk."""

def prepare(request):
    rows=[list(r) for r in request["lines"]]
    odd=False;sequence=[]
    for cue in request["calls"]:
        sequence.append((cue,int(odd)))
        if cue!="trade":
            odd=not odd
    return rows,sequence,request["lead"]
