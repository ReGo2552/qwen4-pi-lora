def bid_timeline(request):
    standing = {}
    snapshots = []
    for i,(name,limit) in enumerate(request['bids']):
        if limit>=request['reserve'] and (name not in standing or standing[name][0]<limit):
            standing[name] = (limit,standing[name][1] if name in standing else i)
        snapshots.append(sorted(standing.items(),key=lambda item:(-item[1][0],item[1][1])))
    return snapshots,request['reserve'],request['step']
