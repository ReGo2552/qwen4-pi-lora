"""Regression families for tile_draws: splitting a bag into several bins does not change exact ordered-pair odds."""
import unittest
from tile_draws import resolve


def reference_cases():
    from fractions import Fraction
    for count in range(2,7):
        for n in (1,2,3):
            bag = [['a',1],['b',n],['a',count-1]]
            total = count+n
            denom = total*(total-1)
            odds = [Fraction(x,denom) for x in (count*(count-1),count*n,n*(n-1))]
            want = [[p.numerator,p.denominator] for p in odds]
            query = {'bag':bag,'pairs':[['a','a'],['b','a'],['b','b']]}
            yield f'two bins of a, total {count}+{n}',query,want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
