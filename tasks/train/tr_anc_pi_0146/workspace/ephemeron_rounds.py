"""Domain calculation for heap-proof; the caller owns the input document."""

def analyze(model):
    roots,edges,conditional,weak=model
    live=set()
    def retain(frontier):
        todo=list(frontier)
        while todo:
            item=todo.pop()
            if item in live:continue
            live.add(item)
            todo.extend(edges[item]-live)
    retain(roots)
    while True:
        candidates={value for table,key,value in conditional
                    if table in live and key in live and value not in live}
        if not candidates:break
        retain(candidates)
        break
    cleared=[[owner,name] for owner,name,target in weak
             if owner in live and target is not None and target not in live]
    return {"live":sorted(live),"cleared":cleared}
