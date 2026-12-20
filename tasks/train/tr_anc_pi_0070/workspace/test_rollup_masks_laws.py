"""Regression families for rollup_masks: a real null dimension remains a group at each applicable prefix level."""
import unittest
from rollup_masks import resolve


def reference_cases():
    for label in ('ink','tone',''):
        for amount in (0,-3,8):
            rows = [[[label,None],None],[[label,None],amount],[[label,''],1]]
            request = {'columns':['family','variant'],'rows':rows}
            result = [[0,[label,None],2,1,amount],[0,[label,''],1,1,1],
                      [1,[label,None],3,2,amount+1],[3,[None,None],3,2,amount+1]]
            yield f'family {label!r}, amount {amount}',request,result


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
