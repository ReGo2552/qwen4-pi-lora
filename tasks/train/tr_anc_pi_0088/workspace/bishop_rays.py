def bishop_rays(state):
    pieces,(x,y) = state
    white = pieces.get((x,y),'B').isupper()
    result = []
    for dx,dy in ((1,1),(1,-1),(-1,1),(-1,-1)):
        a,b = x+dx,y+dy
        while 0<=a<8 and 1<=b<=8:
            piece = pieces.get((a,b))
            if piece and piece.isupper()==white: break
            result.append(chr(97+a)+str(b))
            if piece and piece.isupper()==white: break
            a,b = a+dx,b+dy
    return sorted(result)
