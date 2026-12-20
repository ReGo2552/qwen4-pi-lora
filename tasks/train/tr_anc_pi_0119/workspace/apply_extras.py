def apply_extras(problem):
    names,base,extras = problem
    out = [row.copy() for row in base]
    unmatched = []
    for extra in extras:
        matched = False
        for i,row in enumerate(base):
            if all(row[k]==v for k,v in extra.items() if k in names):
                out[i].update(extra)
                matched = True
        if not matched:
            out.insert(0,extra.copy())
    return out+unmatched
