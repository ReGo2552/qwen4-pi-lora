"""Domain calculation for tangent-plate; the caller owns the input document."""

from math import cos,sin

def analyze(model):
    data,angle=model;out=[]
    for e,n,z in data:
        if z<=1e-10:
            out.append(None);continue
        x,y=e,n
        out.append([round(x*cos(angle)-y*sin(angle),6),round(x*sin(angle)+y*cos(angle),6)])
    return out
