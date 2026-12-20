def deal_pockets(request):
    order = request['pattern']
    bags = {}
    for i,card in enumerate(request['cards']):
        pocket = order[i%len(order)]
        bags.setdefault(pocket,[]).append(card)
    return bags,request['pick']
