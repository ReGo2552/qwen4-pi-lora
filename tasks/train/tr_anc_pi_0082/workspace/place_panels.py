def place_panels(problem):
    (origin_x,origin_y,width,height),root = problem
    def layout(node,w,h):
        if node[0]=='leaf':
            return [[node[1],0,0,w,h]]
        if node[0]=='turn':
            child = layout(node[1],h,w)
            # Child offsets are still those of the page before rotation.
            return [[label,x,y,dy,dx] for label,x,y,dx,dy in child]
        _,axis,raw_gap,p,q,a,b = node
        size = w if axis=='x' else h
        gap = min(size,raw_gap)
        remaining = size-gap
        first = remaining*p//(p+q)
        second = remaining*q//(p+q)
        if axis=='x':
            left = layout(a,first,h)
            rest = layout(b,second,h)
            return left+[[label,x+first+gap,y,rw,rh] for label,x,y,rw,rh in rest]
        top = layout(a,w,first)
        rest = layout(b,w,second)
        return top+[[label,x,y+first+gap,rw,rh] for label,x,y,rw,rh in rest]
    return [[label,origin_x+x,origin_y+y,w,h] for label,x,y,w,h in layout(root,width,height)]
