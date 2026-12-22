"""Input model for quadratic-contours; public names are used by the local proof desk."""

def prepare(request):
    dx, dy = request.get("offset", [0, 0])
    result = []
    for contour in request["outlines"]:
        seq = [(2*(x+dx), 2*(y+dy), on) for x,y,on in contour]
        if not seq:
            result.append((None, []))
        elif seq[0][2]:
            result.append((seq[0][:2], seq[1:]))
        elif seq[-1][2]:
            result.append((seq[-1][:2], seq[:-1]))
        else:
            start = tuple((seq[0][j] + seq[-1][j]) // 2 for j in (0,1))
            result.append((start, seq[1:]))
    return result
