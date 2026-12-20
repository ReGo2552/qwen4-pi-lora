def prefix_totals(prepared):
    width,rows = prepared
    output = []
    for depth in reversed(range(width+1)):
        groups = {}
        for keys,amount in rows:
            counters = groups.setdefault(keys[:depth],[0,0,0])
            counters[0] += 1
            if amount:
                counters[1] += 1
                counters[2] += amount
        mask = (1 << depth)-1
        for group,(records,known,total) in groups.items():
            output.append([mask,list(group)+[None]*(width-depth),records,known,total if known else None])
    return output
