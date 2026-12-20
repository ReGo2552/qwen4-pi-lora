def union_pages(spans):
    merged = []
    for a,b in spans:
        if merged and a <= merged[-1][1]:
            merged[-1][1] = max(merged[-1][1],b)
        else:
            merged.append([a,b])
    return merged
