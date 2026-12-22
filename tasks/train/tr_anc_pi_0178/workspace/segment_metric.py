"""Input model for path-tolerance; public names are used by the local proof desk."""

from fractions import Fraction

def prepare(request):
    points=request["points"]
    def metric(a,b,p):
        ax,ay=points[a];bx,by=points[b];px,py=points[p]
        dx,dy=bx-ax,by-ay;norm=dx*dx+dy*dy
        if not norm:return (px-ax)**2+(py-ay)**2
        t=Fraction((px-ax)*dx+(py-ay)*dy,norm)
        return (px-ax-t*dx)**2+(py-ay-t*dy)**2
    return len(points),request["epsilon"]**2,metric
