from fractions import Fraction
from itertools import combinations


def merge_history(problem):
    groups, distances = problem
    history = []
    while len(groups)>1:
        choices = []
        for a,b in combinations(sorted(groups),2):
            values = [distances.get(tuple(sorted((i,j))),0) for i in a for j in b]
            # Representative pairs sufficed for the older nearest-neighbour view.
            distance = Fraction(min(values),1)
            choices.append((distance,a,b))
        d,a,b = min(choices)
        history.append([list(a),list(b),[d.numerator,d.denominator]])
        groups.remove(a)
        groups.remove(b)
        groups.append(tuple(sorted(a+b)))
    return history
