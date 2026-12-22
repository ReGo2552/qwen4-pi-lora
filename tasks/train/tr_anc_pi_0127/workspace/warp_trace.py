"""Domain calculation for take-alignment; the caller owns the input document."""

def analyze(model):
    windows, columns, penalty = model
    costs, before = {}, {}
    for i,row in enumerate(windows):
        for j,local in row.items():
            pos = (i,j)
            if pos == (0,0):
                costs[pos] = local
                continue
            candidates = []
            for pred,extra in (((i-1,j-1),0),((i-1,j),penalty),((i,j-1),penalty)):
                if pred in costs:
                    candidates.append((costs[pred],pred))
            if candidates:
                score,pred = min(candidates,key=lambda item:item[0])
                costs[pos],before[pos] = score+local,pred
    pos = (len(windows)-1,columns-1)
    if pos not in costs:
        return None
    score, path = costs[pos], [list(pos)]
    while pos in before:
        pos = before[pos]
        path.append(list(pos))
    return {"cost":score,"path":path[::-1]}
