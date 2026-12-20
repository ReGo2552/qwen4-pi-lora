from fractions import Fraction


def draw_odds(problem):
    bag,pairs = problem
    n = sum(bag.values())
    result = []
    for a,b in pairs:
        second = bag[b]
        probability = Fraction(bag[a]*second,n*(n-1)) if n>=2 else Fraction(0)
        result.append([probability.numerator,probability.denominator])
    return result
