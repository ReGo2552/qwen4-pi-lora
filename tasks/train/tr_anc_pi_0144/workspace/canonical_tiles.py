"""Domain calculation for quadrant-brush; the caller owns the input document."""

def analyze(model):
    tree,ops=model
    def tidy(node):
        if isinstance(node,str):return node
        kids=[tidy(v) for v in node]
        if isinstance(kids[0],str) and all(v==kids[0] for v in kids):
            return kids[0]
        return kids
    def dab(node,path,tint):
        if not path:return tint
        kids=[tint]*4 if isinstance(node,str) else list(node)
        i=path[0];kids[i]=dab(kids[i],path[1:],tint)
        return tidy(kids)
    for path,tint in ops:tree=dab(tree,path,tint)
    tree=tidy(tree);leaves=[]
    def visit(node,prefix):
        if isinstance(node,str):
            leaves.append([prefix,node])
        else:
            for i,k in enumerate(node):visit(k,prefix+[i])
    visit(tree,[])
    return {"tree":tree,"leaves":leaves}
