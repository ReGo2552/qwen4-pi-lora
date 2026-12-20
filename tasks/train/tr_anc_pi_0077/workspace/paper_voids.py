from collections import deque


def paper_voids(request):
    grid = request['grid']
    h = len(grid)
    w = len(grid[0]) if h else 0
    available = {(r,c) for r,row in enumerate(grid) for c,v in enumerate(row) if v=='.'}
    outer = {p for p in available if p[0] in (0,h-1) or p[1] in (0,w-1)}
    todo = deque(outer)
    while todo:
        r,c = todo.popleft()
        for dr,dc in ((0,1),(0,-1),(1,0),(-1,0),(1,1)):
            n = r+dr,c+dc
            if n in available and n not in outer:
                todo.append(n)
                outer.add(n)
    return available-outer
