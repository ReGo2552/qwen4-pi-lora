def window_bounds(request):
    def box(coords):
        x,y,a,b = coords
        return min(x,a),min(y,b),max(x,a),max(y,b)
    m,n = box(request['media']),box(request['crop'])
    left,bottom = min(m[0],n[0]),min(m[1],n[1])
    return (left,bottom,min(m[2],n[2]),min(m[3],n[3])),request['marks']
