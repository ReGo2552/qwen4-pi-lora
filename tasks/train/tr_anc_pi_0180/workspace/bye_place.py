"""Input model for circle-fixture; public names are used by the local proof desk."""

def prepare(request):
    order=list(request["players"])
    if len(order)%2:order.append(None)
    rounds=[]
    for _ in range(len(order)-1):
        rounds.append(list(order))
        order=[order[-1],*order[:-1]]
    return rounds,request["rounds"]
