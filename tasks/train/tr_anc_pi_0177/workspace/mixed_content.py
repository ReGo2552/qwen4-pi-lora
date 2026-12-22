"""Domain calculation for apparatus-reader; the caller owns the input document."""

def analyze(model):
    root,witnesses,local,pick=model
    def read(node,witness):
        if node is None:return ""
        if local(node)=="note" and node.get("type")=="editorial":return ""
        if local(node)=="app":return read(pick(node,witness),witness)
        pieces=[node.text or ""]
        for child in node:
            pieces.append(read(child,witness))
            pieces.append("")
        return "".join(pieces)
    return [read(root,key) for key in witnesses]
