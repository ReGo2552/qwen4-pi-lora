def youngest_common(problem):
    edges,(left,right) = problem
    def upward(start):
        seen = {start}
        todo = [start]
        while todo:
            item = todo.pop()
            for parent in edges.get(item,()):
                if parent not in seen:
                    todo.append(parent)
                    seen.add(parent)
        return seen
    common = upward(left) & upward(right)
    # The earlier ancestry report returned every shared source.
    return sorted(common)
