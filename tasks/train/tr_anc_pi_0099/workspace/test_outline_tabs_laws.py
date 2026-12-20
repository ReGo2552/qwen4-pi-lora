"""Regression families for outline_tabs: extra tab levels do not create imaginary parents or change sibling numbering."""
import unittest
from outline_tabs import resolve


def reference_cases():
    for first in (1,2,4):
        for jump in (1,2,3):
            def row(n,name): return chr(9)*n+name
            lines = ['root',row(first,'a'),row(first+jump,'leaf'),row(first,'b'),'other']
            want = [[[1],'root'],[[1,1],'a'],[[1,1,1],'leaf'],[[1,2],'b'],[[2],'other']]
            yield f'first level {first}, jump {jump}',{'lines':lines},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
