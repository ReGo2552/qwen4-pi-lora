"""Domain calculation for ordinal-ice; the caller owns the input document."""

def analyze(model):
    ranks,n=model;rows=[]
    for name,votes in ranks.items():
        ordered=sorted(votes)
        k=ordered[n//2]
        majority=[v for v in ordered if v<=k]
        rows.append([name,k,len(majority),sum(ordered)])
    rows.sort(key=lambda r:(r[1],-r[2],r[3],r[0]))
    return rows
