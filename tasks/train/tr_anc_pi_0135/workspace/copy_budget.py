"""Domain calculation for hinted-hand; the caller owns the input document."""

def analyze(model):
    stock,slots=model
    possible=[set() for _ in slots]
    def visit(path):
        i=len(path)
        if i==len(slots):
            for j,k in enumerate(path):
                possible[j].add(k)
            return
        for k in sorted(slots[i]):
            if stock[k] >= 0:
                stock[k]-=1
                visit(path+[k])
                stock[k]+=1
    visit([])
    return [[list(k) for k in sorted(group)] for group in possible]
