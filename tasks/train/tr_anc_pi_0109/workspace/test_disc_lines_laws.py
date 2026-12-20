"""Regression families for disc_lines: a closing stone turns a whole diagonal; an open edge alone never makes a turn legal."""
import unittest
from disc_lines import resolve


def reference_cases():
    for n in (3,4,6):
        for side,other in [('X','O'),('O','X')]:
            blank = ['.'*n for _ in range(n)]
            frame = [list(row) for row in blank]
            for k in range(1,n): frame[k][k] = other
            before = [''.join(row) for row in frame]
            yield f'open diagonal {n} for {side}',{'board':before,'side':side,'move':[0,0]},before
            frame[-1][-1] = side
            req = {'board':[''.join(row) for row in frame],'side':side,'move':[0,0]}
            for k in range(n):frame[k][k] = side
            yield f'closed diagonal {n} for {side}',req,[''.join(row) for row in frame]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
