from itertools import product


def expand_tag(request):
    wheels = []
    for name,tag in request['wheels']:
        py,abi,platform = tag.split('-')
        triples = product(py.split('.'), abi.split('.'), [platform])
        wheels.append((name,{'-'.join(parts) for parts in triples}))
    return wheels, request['supports']
