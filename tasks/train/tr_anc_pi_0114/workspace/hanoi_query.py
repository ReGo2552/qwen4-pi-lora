def hanoi_query(request):
    n = request['n']
    pegs = (request['src'],request['spare'],request['dst'])
    limit = (1<<n)-1
    ticks = [k if 0<=k<limit else None for k in request['moves']]
    return n,pegs,ticks
