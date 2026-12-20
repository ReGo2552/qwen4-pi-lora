def piece_masks(request):
    pieces = []
    for x,shape in request['pieces']:
        cells = [(r,c) for r,row in enumerate(shape) for c,ch in enumerate(row) if ch=='#']
        if not cells:
            continue
        top = min(r for r,c in cells)
        left = 0
        pieces.append([(r-top,x+c-left) for r,c in cells])
    return [list(row) for row in request['board']],pieces
