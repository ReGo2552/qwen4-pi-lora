"""Regression families for animation_clocks: clock list indexing includes entries named none even when no event is emitted."""
import unittest
from animation_clocks import resolve


def reference_cases():
    for quiet in range(4):
        for delay in (-15,0,20):
            req = {'names':['none']*quiet+['x','y'],'duration':['.025s','.065s'],'delay':[str(delay)+'ms']}
            ds = ([25,65] if quiet%2==0 else [65,25])
            want = [[k,v,max(0,v+delay)] for k,v in zip(('x','y'),ds)]
            yield f'{quiet} silent slots, delay {delay}',req,want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
