def play_drops(data):
    grid,masks = data
    h,w = len(grid),len(grid[0])
    cleared = 0
    for cells in masks:
        def fits(y):
            return all(0<=c<w and 0<=r+y<h and grid[r+y][c]=='.' for r,c in cells)
        if not fits(0):
            continue
        y = 0
        while fits(y+1):
            y += 1
        for r,c in cells:
            grid[r+y][c] = '#'
        keep = list(grid)
        for ri,row in enumerate(grid):
            if '.' not in row:
                keep.pop(ri)
                break
        gone = h-len(keep)
        if gone:
            cleared += gone
            grid = keep+[['.']*w for _ in range(gone)]
    return [[''.join(row) for row in grid],cleared]
