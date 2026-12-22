"""Input model for binder-steps; public names are used by the local proof desk."""

def lift(term,by,below=0):
    tag=term[0]
    if tag=="v":return ["v",term[1]+by if term[1]>=below else term[1]]
    if tag=="f":return term
    if tag=="l":return ["l",lift(term[1],by,below+1)]
    return ["a",lift(term[1],by,below),lift(term[2],by,below)]

def plug(term,arg,depth=0):
    tag=term[0]
    if tag=="v":
        k=term[1]
        if k==depth:return arg
        return ["v",k-1 if k>depth else k]
    if tag=="f":return term
    if tag=="l":return ["l",plug(term[1],arg,depth+1)]
    return ["a",plug(term[1],arg,depth),plug(term[2],arg,depth)]

def prepare(request):
    return request["term"],request["limit"],plug
