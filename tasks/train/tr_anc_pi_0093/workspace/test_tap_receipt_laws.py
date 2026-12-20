"""Regression families for tap_receipt: nested lines and diagnostic comments cannot affect the archived plan count."""
import unittest
from tap_receipt import resolve


def reference_cases():
    for copies in (0,1,2,5):
        for directive in ('todo','TODO','ToDo'):
            lines = ['ok a # '+directive,'not ok b # '+directive,'ok c # skip']
            lines[1:1] = ['    ok nested','  not ok nested']*copies
            lines += ['1..3','# ok diagnostic']
            want = [0,0,1,1,1,True]
            yield f'{copies} nested pairs, {directive}',{'lines':lines},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
