"""Regression families for plural_operands: visible integer/trailing precision is a property of the spelling, not a float."""
import unittest
from plural_operands import resolve


def reference_cases():
    for leading in ('','0','00'):
        for tail in ('','0','00','000'):
            fraction = leading+'12'+tail
            query = {'samples':['-0008.'+fraction]}
            answer = [{'i':'8','v':len(fraction),'w':len(leading)+2,'f':'12'+tail,'t':'12'}]
            yield f'fraction with {len(leading)} leading and {len(tail)} trailing zeros',query,answer


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
