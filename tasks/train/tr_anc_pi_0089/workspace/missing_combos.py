from itertools import combinations


def missing_combos(problem):
    if problem is None:
        return []
    pool,count,total = problem
    if count < 0:
        return []
    return [list(c) for c in combinations(reversed(pool),count) if sum(c)==total]
