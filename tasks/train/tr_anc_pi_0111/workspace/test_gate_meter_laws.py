"""Regression families for gate_meter: correcting an earlier tick can introduce a threshold crossing without changing clock order."""
import unittest
from gate_meter import resolve


def reference_cases():
    for low in (0,2,5):
        for wide in (2,3,10):
            hi = low+wide
            samples = [[2,low+1],[4,low],[1,low],[1,hi],[3,hi]]
            yield f'gate {low}..{hi}',{'samples':samples,'lower':low,'upper':hi},[[1,'high'],[4,'low']]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
