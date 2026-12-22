"""Domain calculation for path-tolerance; the caller owns the input document."""

def analyze(model):
    n,tol,metric=model
    if n<2:return list(range(n))
    keep={0,n-1};pending=[(0,n-1)]
    while pending:
        a,b=pending.pop()
        if b-a<=1:continue
        middle=max(range(a+1,b),key=lambda p:(metric(a,b,p),-p))
        if metric(a,b,middle)>tol:
            keep.add(middle)
            pending.append((a,middle))
    return sorted(keep)
