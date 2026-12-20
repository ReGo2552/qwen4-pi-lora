def overlap_mass(data):
    a,b = data
    keys = a.keys()|b.keys()
    shared = sum(min(a[k],b[k]) for k in keys)
    total = len(keys)
    return [shared,total]
