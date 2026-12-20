def gate_events(problem):
    samples,low,high = problem
    state = 'low'
    edges = []
    for tick,value in samples:
        if state=='low' and value>=high:
            state = 'high'
        elif state=='high' and value<low:
            state = 'low'
        else:
            continue
        edges.append([tick,state])
    return edges
