"""Regression families for logic_probe: resolved truth table survives reordered dependent inversions."""
import unittest
from logic_probe import resolve


def reference_cases():
    for a in (None,0,1):
        for b in (None,0,1):
            conjunction = 0 if 0 in (a,b) else (1 if (a,b)==(1,1) else None)
            disjunction = 1 if 1 in (a,b) else (0 if (a,b)==(0,0) else None)
            gates = [['m','NOT','n'],['n','NOT','both'],['both','AND','a','b'],['any','OR','a','b']]
            for order in (gates,gates[::-1]):
                req = {'inputs':{'a':a,'b':b},'gates':order,'probe':['m','any','both']}
                yield f'{a} and/or {b} first={order[0][0]}',req,[conjunction,disjunction,conjunction]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
