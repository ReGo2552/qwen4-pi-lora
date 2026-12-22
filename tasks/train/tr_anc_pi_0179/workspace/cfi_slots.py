"""Input model for epub-text-slots; public names are used by the local proof desk."""

def prepare(request):
    def lookup(path):
        node=request["tree"]
        for pos,step in enumerate(path):
            if step<1 or not isinstance(node,dict) or "tag" not in node:return None
            kids=node.get("children",[]);elements=[k for k in kids if isinstance(k,dict) and "tag" in k]
            if step%2==0:
                k=step//2-1
                if k>=len(elements):return None
                node=elements[k]
            else:
                index=step//2
                if pos!=len(path)-1 or index>len(elements):return None
                parts=[];seen=0
                for item in kids:
                    if isinstance(item,str) and seen==index:parts.append(item)
                    elif isinstance(item,dict) :seen+=1
                return "".join(parts)
        return None
    return [(lookup(path),offset) for path,offset in request["queries"]]
