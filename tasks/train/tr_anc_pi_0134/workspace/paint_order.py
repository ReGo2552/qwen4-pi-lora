"""Domain calculation for diorama-painter; the caller owns the input document."""

def analyze(model):
    root,ranked,hidden=model
    order=[]
    agenda=[root]
    while agenda:
        node=agenda.pop()
        if node in ranked:
            far,near=ranked[node]
            agenda.extend([far,near])
        elif node not in hidden:
            order.append(node)
    return {"order":order,"joins":[[a,b] for a,b in zip(order,order[1:])]}
