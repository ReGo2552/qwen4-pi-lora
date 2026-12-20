def animation_ends(prepared):
    names,durations,delays = prepared
    rows = []
    for i,name in enumerate(names):
        if name=='none': continue
        pos = len(rows)
        dur = durations[pos % len(durations)]
        start = delays[pos % len(delays)]
        rows.append([name,dur,max(0,start+dur)])
    return rows
