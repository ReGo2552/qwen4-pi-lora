"""Input model for bisect-desk; public names are used by the local proof desk."""

def prepare(request):
    graph=request["parents"]
    def ancestors(k):
        seen=set();todo=[k]
        while todo:
            p=todo.pop()
            if p not in seen:
                seen.add(p);todo.extend(graph.get(p,[]))
        return seen
    opened=ancestors(request["bad"])
    for k in request["good"]:opened.discard(k)
    return opened,ancestors,set(request["skip"]),request["bad"]
