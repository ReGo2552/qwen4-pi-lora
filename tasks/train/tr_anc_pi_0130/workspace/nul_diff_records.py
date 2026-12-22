"""Input model for numstat-shelves; public names are used by the local proof desk."""

def prepare(request):
    cols = request["records"].split("\0")
    result = []
    i = 0
    while i < len(cols) and cols[i]:
        a,d,path = cols[i].split("\t",2)
        i += 1
        if path:
            old = new = path
        else:
            old,new = cols[i+1],cols[i]
            i += 2
        result.append((old,new,a,d))
    return result, request["depth"]
