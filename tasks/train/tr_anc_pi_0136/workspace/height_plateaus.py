"""Input model for relief-peaks; public names are used by the local proof desk."""

def prepare(request):
    h=request["height"];rows,cols=len(h),len(h[0]);left={(y,x) for y in range(rows) for x in range(cols)}
    def nb(p):
        y,x=p
        return [(i,j) for i,j in ((y-1,x),(y+1,x),(y,x-1),(y,x+1)) if 0<=i<rows and 0<=j<cols]
    summits=[]
    while left:
        p=min(left); stack=[p];group=set();adj=set()
        while stack:
            q=stack.pop()
            if q in group:continue
            group.add(q);left.discard(q)
            for j in nb(q):
                if h[j[0]][j[1]]==h[p[0]][p[1]]:stack.append(j)
                else:adj.add(h[j[0]][j[1]])
        level=h[p[0]][p[1]]
        if not all(v>level for v in adj):
            summits.append((p,level))
    return h,nb,summits,request["floor"]
