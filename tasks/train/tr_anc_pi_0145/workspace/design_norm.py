"""Input model for axis-calibration; public names are used by the local proof desk."""

from fractions import Fraction

def prepare(request):
    lo,default,hi=request["range"];norm=[]
    for value in request["positions"]:
        value=min(hi,max(lo,value))
        width=hi-lo
        norm.append(Fraction(value-default,width))
    anchors=sorted((Fraction(str(a)),Fraction(str(b))) for a,b in request["map"])
    return anchors,norm
