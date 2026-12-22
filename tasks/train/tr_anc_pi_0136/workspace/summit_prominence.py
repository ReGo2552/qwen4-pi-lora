"""Domain calculation for relief-peaks; the caller owns the input document."""

import heapq

def analyze(model):
    h,nb,summits,floor=model
    result=[]
    for p,height in summits:
        seen=set(); queue=[(-height,p)];saddle=floor
        while queue:
            neg,q=heapq.heappop(queue)
            if q in seen:continue
            seen.add(q)
            if h[q[0]][q[1]]>height:
                saddle=-neg
                break
            for n in nb(q):
                if n not in seen:
                    limit=h[n[0]][n[1]]
                    heapq.heappush(queue,(-limit,n))
        result.append([*p,height,saddle,height-saddle])
    return result
