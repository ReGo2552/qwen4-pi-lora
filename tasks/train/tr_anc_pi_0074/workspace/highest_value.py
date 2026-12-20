def highest_value(problem):
    events,before = problem
    best = [(0,())]
    def order(plan):
        score,names = plan
        return (-score,-len(names),names)
    for (name,start,end,value),j in zip(events,before):
        score,old = best[j]
        candidate = (score+value,old+(name,))
        # The old list left the incumbent in place on an exact score tie.
        best.append(candidate if candidate[0] > best[-1][0] else best[-1])
    score,ids = best[-1]
    return [score,list(ids)]
