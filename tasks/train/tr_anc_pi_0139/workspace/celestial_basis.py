"""Input model for tangent-plate; public names are used by the local proof desk."""

import math

def prepare(request):
    def vec(lon,lat):
        a,b=map(math.radians,(lon,lat))
        return [math.cos(b)*math.cos(a),math.cos(b)*math.sin(a),math.sin(b)]
    a,b=map(math.radians,request["center"])
    east=[-math.sin(a),math.cos(a),0]
    north=[-math.sin(b)*math.cos(a),-math.sin(b)*math.sin(a),math.sin(b)]
    front=vec(*request["center"])
    basis=(east,north,front)
    data=[]
    for point in request["samples"]:
        p=vec(*point)
        data.append([sum(x*y for x,y in zip(p,axis)) for axis in basis])
    return data,math.radians(request["turn"])
