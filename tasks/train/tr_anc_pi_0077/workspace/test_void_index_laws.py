"""Regression families for void_index: sealed rectangular air regions have closed-form area and exposed faces."""
import unittest
from void_index import resolve


def reference_cases():
    for height in (1,2,3,5):
        for width in (1,2,4):
            solid = '#'* (width+2)
            rows = [solid]+['#'+'.'*width+'#']*height+[solid]
            req = {'grid':rows}
            yield f'{height}x{width} courtyard',req,[[1,1,height*width,2*(height+width)]]
            corner = ['.'+solid[1:]]+rows[1:]
            yield f'exterior touches one corner {height}x{width}',{'grid':corner},[[1,1,height*width,2*(height+width)]]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
