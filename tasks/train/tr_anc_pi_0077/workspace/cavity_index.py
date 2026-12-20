def cavity_index(air):
    remaining = set(air)
    out = []
    while remaining:
        seed = min(remaining)
        todo = [seed]
        remaining.remove(seed)
        size = faces = 0
        while todo:
            r,c = todo.pop()
            size += 1
            for n in ((r+1,c),(r-1,c),(r,c+1),(r,c-1)):
                if n not in remaining:
                    faces += 1
                elif n in remaining:
                    remaining.remove(n)
                    todo.append(n)
        out.append([*seed,size,4*size])
    return out
