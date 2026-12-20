def gather_hunks(data):
    a,b,lengths = data
    i = j = 0
    hunks = []
    open_group = None
    while i < len(a) or j < len(b):
        if i < len(a) and j < len(b) and a[i] == b[j]:
            i += 1
            j += 1
            continue
        if open_group is None:
            open_group = [i,j,[],[]]
            hunks.append(open_group)
        if j == len(b) or (i < len(a) and lengths[i+1][j] > lengths[i][j+1]):
            open_group[2].append(a[i])
            i += 1
        else:
            open_group[3].append(b[j])
            j += 1
    return hunks
