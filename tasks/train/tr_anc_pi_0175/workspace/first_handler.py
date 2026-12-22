"""Domain calculation for dispatch-linearizer; the caller owns the input document."""

def analyze(model):
    orders,handlers=model
    out=[]
    for names in orders:
        if names is None:
            out.append(None);continue
        handler=next((handlers[k] for k in reversed(names) if k in handlers),None)
        out.append({"mro":names,"handler":handler})
    return out
