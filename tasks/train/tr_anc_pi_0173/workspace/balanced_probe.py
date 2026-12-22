"""Domain calculation for bisect-desk; the caller owns the input document."""

def analyze(model):
    opened,ancestors,skip,bad=model
    options=[]
    for key in opened-skip-{bad}:
        x=len(opened & ancestors(key))
        options.append((x,key))
    return {"open":sorted(opened),"next":min(options)[1] if options else None}
