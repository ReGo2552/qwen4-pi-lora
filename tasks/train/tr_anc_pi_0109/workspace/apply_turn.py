def apply_turn(data):
    board,side,(r,c),captured = data
    if not board: return board
    grid = [list(row) for row in board]
    grid[r][c] = side
    for y,x in captured: grid[y][x] = side
    return [''.join(row) for row in grid]
