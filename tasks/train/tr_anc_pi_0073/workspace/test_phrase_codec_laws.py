"""Regression families for phrase_codec: left and right children obey different bracket rules at the same precedence."""
import unittest
from phrase_codec import resolve


def reference_cases():
    for op in '+-*/':
        family = '+-' if op in '+-' else '*/'
        for inner in family:
            rhs = {'tokens':[op,'one',inner,'two','three']}
            lhs = {'tokens':[op,inner,'one','two','three']}
            yield f'right {op}/{inner}',rhs,'one'+op+'(two'+inner+'three)'
            yield f'left {op}/{inner}',lhs,'one'+inner+'two'+op+'three'


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
