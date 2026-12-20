"""Regression families for piece_drop: closing a one-column shaft can clear several rows while preserving a marker above them."""
import unittest
from piece_drop import resolve


def reference_cases():
    for width in (2,3,5):
        for depth in (1,2,3):
            board = ['.'*width,'#'+'.'*(width-1)]+['#'*(width-1)+'.']*depth
            for padding in ('','.'):
                shape = [padding+'#']*depth
                expected = ['.'*width]*(depth+1)+['#'+'.'*(width-1)]
                yield f'{width} columns {depth} clears, border {len(padding)}',{'board':board,'pieces':[[width-1,shape]]},[expected,depth]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
