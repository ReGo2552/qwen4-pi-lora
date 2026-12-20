"""Regression families for desk_stack: prints and stack writes on a failing line are both provisional."""
import unittest
from desk_stack import resolve


def reference_cases():
    for prior in (-2,0,7):
        for name in ('missing','1/2','bad'):
            req = {'lines':[f'{prior} ; initial stack','dup . 12 '+name,'. ; print the surviving value']}
            want = {'stack':[],'printed':[prior],'bad':[2]}
            yield f'value {prior}, unknown token {name}',req,want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
