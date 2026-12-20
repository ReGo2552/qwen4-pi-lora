def visible_marks(data):
    (l,b,r,t),points = data
    report = []
    for i,(x,y) in enumerate(points):
        if l <= x <= r and b <= y <= t:
            report.append([i,x-l,y-b])
    return report
