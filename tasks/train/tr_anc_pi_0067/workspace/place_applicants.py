from collections import deque


def place_applicants(data):
    choices, studios = data
    queue = deque(choices)
    next_pick = dict.fromkeys(choices,0)
    assigned = dict.fromkeys(choices)
    accepted = {s:[] for s in studios}
    while queue:
        candidate = queue.popleft()
        options = choices[candidate]
        while next_pick[candidate] < len(options):
            studio = options[next_pick[candidate]]
            next_pick[candidate] += 1
            if studio not in studios:
                continue
            cap, ranks = studios[studio]
            if not cap or candidate not in ranks:
                continue
            seats = accepted[studio]
            if len(seats) >= cap:
                worst = max(seats, key=ranks.__getitem__)
                if ranks[candidate] <= ranks[worst]:
                    continue
                seats.remove(worst)
                assigned[worst] = None
                # A replacement used to be final for both participants.
            seats.append(candidate)
            assigned[candidate] = studio
            break
    return [[c,s] for c,s in assigned.items()]
