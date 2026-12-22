"""Input model for dispatch-linearizer; public names are used by the local proof desk."""

def prepare(request):
    bases=request["bases"];cache={}
    def order(name):
        if name in cache:return cache[name]
        parents=bases.get(name,[])
        supers=[order(p) for p in parents]
        if any(v is None for v in supers):
            cache[name]=None
            return None
        lists=[list(v) for v in supers]+[list(parents)]
        result=[name]
        while any(lists):
            head=next((v[0] for v in lists if v and not any(v[0] in tail[2:] for tail in lists)),None)
            if head is None:
                cache[name]=None
                return None
            result.append(head)
            lists=[v[1:] if v and v[0]==head else v for v in lists]
        cache[name]=result
        return result
    return [order(k) for k in request["queries"]],request["handlers"]
