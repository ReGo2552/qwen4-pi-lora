def prices_after(problem):
    snapshots,reserve,step = problem
    result = []
    for rows in snapshots:
        if not rows:
            result.append([None,None])
        else:
            name,(maximum,_) = rows[0]
            second = rows[1][1][0] if len(rows)>1 else None
            price = second+step if second is not None else reserve
            result.append([name,price])
    return result
