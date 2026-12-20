def cage_bounds(request):
    fixed = request['fixed']
    limit = request['limit']
    if (len(fixed)>request['cells'] or len(set(fixed))!=len(fixed) or
        any(x<1 or x>limit for x in fixed)):
        return None
    pool = [d for d in range(1,limit+1) if d not in fixed]
    return pool,request['cells']-len(fixed),request['target']
