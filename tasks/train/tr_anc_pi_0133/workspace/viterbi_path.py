"""Domain calculation for gesture-lattice; the caller owns the input document."""

def analyze(model):
    labels,start,arcs,emissions=model
    if not emissions:
        return [0,[]]
    previous={q:(emissions[0][q],[q]) for q in labels if q in start and q in emissions[0]}
    for row in emissions[1:]:
        current={}
        for q in labels:
            if q not in row:
                continue
            candidates=[(v+arcs[p,q]+row[q],path+[q]) for p,(v,path) in previous.items() if (p,q) in arcs]
            if candidates:
                current[q]=min(candidates,key=lambda pair:(-pair[0],pair[1]))
        previous=current
    if not previous:
        return None
    v,path=min(previous.values(),key=lambda pair:(-pair[0],pair[1]))
    return [v,path]
