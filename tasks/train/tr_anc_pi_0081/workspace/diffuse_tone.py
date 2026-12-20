def diffuse_tone(problem):
    levels, scans = problem
    out = [['0'] * len(row) for row in levels]
    for r,(step,order) in enumerate(scans):
        for c in order:
            value = levels[r][c]
            lit = value > 128
            out[r][c] = '1' if lit else '0'
            err = value-(255 if lit else 0)
            for dr,dc,weight in ((0,1,7),(1,-1,3),(1,0,5),(1,1,1)):
                rr,cc = r+dr,c+dc
                if rr < len(levels) and 0 <= cc < len(levels[rr]):
                    levels[rr][cc] += err*weight/16
    return [''.join(row) for row in out]
