def number_outline(rows):
    stack = []
    counts = {}
    output = []
    for depth,label in rows:
        while stack and stack[-1][0] > depth:
            stack.pop()
        parent = stack[-1][1] if stack else ()
        counts[parent] = counts.get(parent,0)+1
        path = parent+(counts[parent],)
        stack.append((depth,path))
        output.append([list(path),label])
    return output
