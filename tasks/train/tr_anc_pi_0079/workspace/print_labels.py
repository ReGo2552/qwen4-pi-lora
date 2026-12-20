def letter_suffix(index):
    chars = []
    while index:
        index, rest = 0,(index-1)%26
        chars.append(chr(ord('a')+rest))
    return ''.join(reversed(chars))


def print_labels(problem):
    order,labels,groups = problem
    for entries in groups.values():
        if len(entries)<2:
            continue
        entries.sort(key=lambda pair: pair[1])
        for pos,(_,key) in enumerate(entries,1):
            labels[key] += letter_suffix(pos)
    return [[key,labels[key]] for key in order]
