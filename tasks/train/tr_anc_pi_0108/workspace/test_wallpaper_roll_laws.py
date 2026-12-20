"""Regression families for wallpaper_roll: full-repeat strips reset to the targeted phase after each cut."""
import unittest
from wallpaper_roll import resolve


def reference_cases():
    for period in (3,5,7):
        for drop in (1,-1,2):
            req = {'phase':period-1,'period':period,'drop':drop,'heights':[period,period,period]}
            trims = [1,drop%period,drop%period]
            want = [trims,3*period+sum(trims),(2*drop)%period]
            yield f'period {period}, signed drop {drop}',req,want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
