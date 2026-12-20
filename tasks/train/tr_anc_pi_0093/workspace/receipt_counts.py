def receipt_counts(data):
    plan,rows = data
    counts = [0]*5
    for ok,directive in rows:
        if directive == 'skip':
            slot = 2
        elif directive == 'todo':
            slot = 3
        else:
            slot = 0 if ok else 1
        counts[slot] += 1
    return counts+[None if plan is None else plan==len(rows)]
