from collections import Counter


def desired_moves(request):
    positions = request['places']
    forbidden = set(request['blocked'])
    goal = {}
    for index,(pos,dest) in enumerate(zip(positions,request['aim'])):
        if dest is not None and dest != pos and dest not in forbidden:
            goal[index] = dest
    counts = Counter(goal.values())
    goal = {k:v for k,v in goal.items() if counts[v] >= 1}
    return positions, goal
