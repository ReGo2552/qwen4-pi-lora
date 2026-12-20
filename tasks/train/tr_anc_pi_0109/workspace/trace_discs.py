def trace_discs(request):
    board = request['board']
    r,c = request['move']
    side = request['side']
    if not (0<=r<len(board) and 0<=c<len(board[0])) or board[r][c]!='.':
        return board,side,(r,c),[]
    lines = []
    for dr in (-1,0,1):
        for dc in (-1,0,1):
            if dr==dc: continue
            y,x = r+dr,c+dc
            captured = []
            while 0<=y<len(board) and 0<=x<len(board[0]) and board[y][x] not in (side,'.'):
                captured.append((y,x))
                y,x = y+dr,x+dc
            if 0<=y<len(board) and 0<=x<len(board[0]) and board[y][x]==side:
                lines += captured
    return board,side,(r,c),lines
