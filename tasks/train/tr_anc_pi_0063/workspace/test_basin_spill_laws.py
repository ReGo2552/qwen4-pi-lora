"""Regression families for basin_spill: a saddle gates depressed cells but not a disconnected cavity."""
import unittest
from basin_spill import resolve


def reference_cases():
    for outlet in (-4,0,3):
        for saddle in (4,7,12):
            for pit in (-5,-1,2):
                # The west and east pockets communicate only through the middle.
                grid = [[outlet,saddle,pit,None,pit]]
                one = {'height':grid,'outlets':[[0,0],[0,3],[7,2]]}
                yield f'one drain {outlet}/{saddle}/{pit}',one,[[outlet,saddle,saddle,None,None]]
                two = {'height':grid,'outlets':[[0,0],[0,2]]}
                yield f'two drains {outlet}/{saddle}/{pit}',two,[[outlet,saddle,pit,None,None]]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
