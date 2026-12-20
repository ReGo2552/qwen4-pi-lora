def collect_fan(data):
    bags,pick = data
    collected = []
    for name in pick:
        stack = bags.pop(name,[])
        collected.extend(stack)
    return [collected,sum(len(cards) for cards in bags.values())]
