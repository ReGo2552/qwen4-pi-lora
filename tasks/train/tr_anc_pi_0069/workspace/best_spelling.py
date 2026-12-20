def best_spelling(problem):
    label, words = problem
    # Suffix entries store length, number of best paths and canonical path.
    result = {len(label):(0,1,())}
    for i in reversed(range(len(label))):
        for tile in words.get(label[i],[]):
            end = i+len(tile)
            if not label.startswith(tile,i) or end not in result:
                continue
            n,count,tail = result[end]
            candidate = (n+1,count,(tile,)+tail)
            if i not in result or candidate[0] < result[i][0]:
                result[i] = candidate
            elif candidate[0] == result[i][0]:
                length,old_count,old_path = result[i]
                # The original sign preview kept only one rendering of an equal solution.
                result[i] = (length,1,max(old_path,candidate[2]))
    if 0 not in result:
        return None
    length,count,path = result[0]
    return [length,count,list(path)]
