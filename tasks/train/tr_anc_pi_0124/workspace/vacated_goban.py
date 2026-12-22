"""Input model for territory-proof; public names are used by the local proof desk."""

def prepare(request):
    board = [list(row) for row in request["rows"]]
    h, w = len(board), len(board[0])
    def neighbours(y,x):
        for yy,xx in ((y-1,x),(y+1,x),(y,x-1),(y,x+1)):
            if 0<=yy<h and 0<=xx<w:
                yield yy,xx
    removed = set()
    for y,x in request["dead"]:
        color = board[y][x]
        if color == "." or (y,x) in removed:
            continue
        todo = [(y,x)]
        while todo:
            p = todo.pop()
            if p in removed:
                continue
            removed.add(p)
            todo.extend(q for q in neighbours(*p) if q in removed and board[q[0]][q[1]] == color)
    for y,x in removed:
        board[y][x] = "."
    return board, neighbours, request["komi2"]
