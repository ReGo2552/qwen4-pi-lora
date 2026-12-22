"""Domain calculation for domino-proofline; the caller owns the input document."""

def analyze(model):
    start,incident,size=model
    def search(vertex,used,path):
        if len(used)==size:return path
        for label,dst in incident.get(vertex,[]):
            if label not in used:
                full=search(dst,used|{label},path+[[label,vertex,dst]])
                return full
        return None
    return search(start,set(),[])
