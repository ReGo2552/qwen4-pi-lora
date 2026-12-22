"""Domain calculation for spline-probe; the caller owns the input document."""

from fractions import Fraction

def analyze(model):
    p,U,frames = model
    result = []
    for k,t,section in frames:
        d = list(map(Fraction,section))
        for r in range(1,p+1):
            for j in range(r,p+1):
                i = k-p+j
                span = U[i+p-r+1]-U[i]
                alpha = Fraction(t-U[i],span) if span else Fraction(0)
                d[j] = (1-alpha)*d[j-1]+alpha*d[j]
        value = d[p]
        result.append([value.numerator,value.denominator])
    return result
