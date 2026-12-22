"""Domain calculation for clade-ruler; the caller owns the input document."""

def analyze(model):
    root, pairs = model
    paths = {}
    def walk(node, route):
        name,children,_ = node
        if name is not None:
            paths[name] = route
            return
        for i,kid in enumerate(children):
            walk(kid,route+[(i,kid[2])])
    walk(root,[])
    result = []
    for left,right in pairs:
        a,b = paths[left],paths[right]
        k = 0
        while k<min(len(a),len(b)) and a[k][0]==b[k][0]:
            k += 1
        result.append(sum(d for _,d in a)+sum(d for _,d in b))
    return result
