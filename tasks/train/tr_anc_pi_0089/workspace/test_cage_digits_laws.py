"""Regression families for cage_digits: with one empty cell the remaining sum uniquely determines its digit."""
import unittest
from cage_digits import resolve


def reference_cases():
    for fixed in ([2],[1,4],[2,5,7]):
        for missing in (0,1,3,7,9):
            query = {'fixed':fixed,'cells':len(fixed)+1,'target':sum(fixed)+missing,'limit':8}
            value = [[missing]] if 1<=missing<=8 and missing not in fixed else []
            yield f'{fixed}, missing candidate {missing}',query,value


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
