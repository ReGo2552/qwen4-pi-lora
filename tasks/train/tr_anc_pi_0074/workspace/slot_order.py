from bisect import bisect_right


def slot_order(request):
    events = sorted(request['slots'],key=lambda x:(x[2],x[1],x[0]))
    ends = [e[2] for e in events]
    before = []
    for i,(_,start,_,_) in enumerate(events):
        bound = start+request['gap']
        before.append(bisect_right(ends,bound,0,i))
    return events,before
