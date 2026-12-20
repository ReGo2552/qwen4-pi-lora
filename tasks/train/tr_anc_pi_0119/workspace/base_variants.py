from itertools import product


def base_variants(request):
    names = [name for name,_ in request['axes']]
    rows = []
    for values in product(*(v for _,v in request['axes'])):
        row = dict(zip(names,values))
        excluded = any(row==x for x in request['exclude'])
        if not excluded: rows.append(row)
    return names,rows,request['extras']
