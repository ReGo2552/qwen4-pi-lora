def roll_targets(request):
    cycle = request['period']
    targets = []
    for i,height in enumerate(request['heights']):
        targets.append((request['drop']%cycle,height))
    return cycle,request['phase'],targets
