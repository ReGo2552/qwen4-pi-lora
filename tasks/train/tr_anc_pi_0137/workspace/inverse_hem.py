"""Domain calculation for dart-grading; the caller owns the input document."""

def analyze(model):
    seams,points,queries=model
    forward=[]
    for p in points:
        removed=sum(max(0,min(p,b)-a) for a,b,_ in seams)
        forward.append(p-removed)
    inverse=[]
    for q in queries:
        add=0
        for a,b,crease in seams:
            if q<crease:break
            if q==crease:
                inverse.append([a,a])
                break
            add+=b-a
        else:
            inverse.append([q+add,q+add])
            continue
        if q<crease:
            inverse.append([q+add,q+add])
    return {"finished":forward,"source":inverse}
