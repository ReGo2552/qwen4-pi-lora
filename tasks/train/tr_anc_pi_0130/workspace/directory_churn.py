"""Domain calculation for numstat-shelves; the caller owns the input document."""

def analyze(model):
    rows,depth = model
    output = {}
    def folder(path):
        fields = [p for p in path.split("/")[:-1] if p]
        return "/".join(fields[:depth]) or "."
    def counter(path):
        return output.setdefault(folder(path),{"additions":0,"deletions":0,"files":0,"binary":0})
    for old,new,a,d in rows:
        dst = counter(new)
        dst["files"] += 1
        if a == "-":
            dst["binary"] += 1
        else:
            dst["additions"] += int(a)
            dst["deletions"] += int(d)
    return output
