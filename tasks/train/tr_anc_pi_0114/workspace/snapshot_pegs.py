def snapshot_pegs(problem):
    n,(start,spare,end),queries = problem
    result = []
    for tick in queries:
        if tick is None:
            result.append(None)
            continue
        at = []
        for disk in range(1,n+1):
            turns = (tick+(1<<(disk-1)))>>disk
            cycle = (start,end,spare)
            at.append(cycle[turns%3])
        result.append(at)
    return result
