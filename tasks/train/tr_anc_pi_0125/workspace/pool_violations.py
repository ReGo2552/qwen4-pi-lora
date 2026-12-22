"""Domain calculation for monotone-blocks; the caller owns the input document."""

from fractions import Fraction

def analyze(model):
    points, decreasing = model
    blocks = []
    for point in points:
        blocks.append(point)
        if len(blocks) > 1:
            a,b = blocks[-2:]
            cross = a[2]*b[3] - b[2]*a[3]
            if (cross > 0 if decreasing else cross < 0):
                break
            blocks[-2:] = [(a[0],b[1],a[2]+b[2],a[3]+b[3])]
    report = []
    for x0,x1,total,weight in blocks:
        mean = Fraction(total,weight)
        report.append([x0,x1,mean.numerator,mean.denominator,weight])
    return report
