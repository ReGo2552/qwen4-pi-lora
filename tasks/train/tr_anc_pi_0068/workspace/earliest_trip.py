from heapq import heappush, heappop


def earliest_trip(problem):
    edges, origin, goal, start, change = problem
    queue = [(start,0,(),origin)]
    best = {}
    while queue:
        at,n,codes,station = heappop(queue)
        key = station
        if key in best:
            continue
        best[key] = (n,codes)
        if station == goal:
            return [at,list(codes)]
        ready = at + (change if n else 0)
        for leave,land,dest,code in edges.get(station,[]):
            if leave <= ready:
                continue
            heappush(queue,(land,n+1,codes+(code,),dest))
    return None
