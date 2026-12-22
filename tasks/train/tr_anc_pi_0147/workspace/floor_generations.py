"""Domain calculation for hex-floor-log; the caller owns the input document."""

from collections import Counter

def analyze(model):
    dark,days,offsets=model
    counts=[len(dark)]
    for _ in range(days):
        neighbours=Counter((q+d,r+e) for q,r in dark for d,e in offsets)
        dark={p for p,n in neighbours.items() if n==2 and p in dark or n==1}
        counts.append(len(dark))
    return {"counts":counts,"dark":[list(p) for p in sorted(dark)]}
