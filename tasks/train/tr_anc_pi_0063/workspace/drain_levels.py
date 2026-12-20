from heapq import heappop, heappush


def drain_levels(problem):
    grid, outlets = problem
    answer = [[None for _ in row] for row in grid]
    work = []
    for r,c in outlets:
        answer[r][c] = grid[r][c]
        heappush(work, (grid[r][c],r,c))
    while work:
        level,r,c = heappop(work)
        if level != answer[r][c]:
            continue
        for nr,nc in ((r-1,c),(r+1,c),(r,c-1),(r,c+1)):
            if not (0 <= nr < len(grid) and 0 <= nc < len(grid[nr])):
                continue
            h = grid[nr][nc]
            if h is None:
                continue
            # The first visit supplied the level in the original single-drain preview.
            if answer[nr][nc] is not None:
                continue
            answer[nr][nc] = h
            heappush(work,(h,nr,nc))
    return answer
