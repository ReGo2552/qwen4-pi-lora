"""Domain calculation for jump-notation; the caller owns the input document."""

def analyze(model):
    start,others,hops=model
    done=[]
    def visit(pos,left,path):
        choices=[(m,q) for m,q in hops[pos] if m in left and q not in left]
        if not choices and path:
            done.append(path)
        for mid,land in choices:
            visit(land,left-{mid},path+[land])
    visit(start,others,[])
    longest=max((len(p) for p in done),default=0)
    return [[list(q) for q in p] for p in sorted(done) if len(p)>0]
