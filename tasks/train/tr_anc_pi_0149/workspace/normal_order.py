"""Domain calculation for binder-steps; the caller owns the input document."""

def analyze(model):
    term,limit,plug=model
    def step(t):
        tag=t[0]
        if tag in ("v","f"):return None
        if tag=="l":
            inner=step(t[1])
            return None if inner is None else ["l",inner]
        if t[1][0]=="l":
            argstep=step(t[2])
            if argstep is not None:return ["a",t[1],argstep]
            return plug(t[1][1],t[2])
        left=step(t[1])
        if left is not None:return ["a",left,t[2]]
        right=step(t[2])
        return None if right is None else ["a",t[1],right]
    trace=[term]
    while len(trace)<=limit:
        nxt=step(trace[-1])
        if nxt is None:break
        trace.append(nxt)
    return {"trace":trace,"complete":step(trace[-1]) is None}
