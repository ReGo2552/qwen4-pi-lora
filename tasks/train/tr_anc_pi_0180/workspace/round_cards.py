"""Domain calculation for circle-fixture; the caller owns the input document."""

def analyze(model):
    rounds,queries=model;result=[]
    for t in queries:
        row=rounds[(t-1)%len(rounds)];pairs=[];bye=None
        for i in range(len(row)//2):
            a,b=row[i],row[i+len(row)//2]
            if a is None or b is None:bye=b if a is None else a
            else:pairs.append([a,b])
        result.append({"pairs":pairs,"bye":bye})
    return result
