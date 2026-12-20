from fractions import Fraction


def scan_grid(request):
    levels = [[Fraction(x) for x in row] for row in request['pixels']]
    scans = []
    for r,row in enumerate(levels):
        step = 1
        columns = range(len(row)) if step>0 else reversed(range(len(row)))
        scans.append((step,list(columns)))
    return levels,scans
