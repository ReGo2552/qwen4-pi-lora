"""Domain calculation for ephemeris-strip; the caller owns the input document."""

from bisect import bisect_right
from fractions import Fraction

def analyze(model):
    records,queries=model
    times=[row[0] for row in records];out=[]
    for t in queries:
        k=bisect_right(times,t)
        if k==0 or k==len(times):
            value=Fraction(records[0 if k==0 else -1][1])
        else:
            a,p,m=records[k-1];b,q,n=records[k];span=b-a
            u=Fraction(t-a,span)
            value=((2*u**3-3*u**2+1)*p+(u**3-2*u**2+u)*m
                   +(-2*u**3+3*u**2)*q+(u**3-u**2)*span*n)
        out.append([value.numerator,value.denominator])
    return out
