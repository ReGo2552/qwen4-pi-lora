"""Domain calculation for axis-calibration; the caller owns the input document."""

from bisect import bisect_right

def analyze(model):
    anchors,positions=model
    keys=[a for a,_ in anchors];out=[]
    for pos in positions:
        i=max(0,min(len(keys)-2,bisect_right(keys,pos)-1))
        left,lv=anchors[i];right,rv=anchors[i+1]
        u=(pos-left)
        mapped=lv+(rv-lv)*u
        out.append([mapped.numerator,mapped.denominator])
    return out
