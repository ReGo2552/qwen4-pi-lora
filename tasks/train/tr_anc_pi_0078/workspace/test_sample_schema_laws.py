"""Regression families for sample_schema: requiredness uses object population, not number of arrays, nulls or scalar samples."""
import unittest
from sample_schema import resolve


def reference_cases():
    for n in (1,2,3):
        for absent in (0,1,2):
            for padding in (0,2):
                rows = [{'slot':None}]*n + [{}]*absent + [False]*padding
                if padding: kinds=['bool','object']
                else: kinds=['object']
                expected = {'types':kinds,'fields':{'slot':[not absent,{'types':['null']}]}}
                yield f'present {n}, missing {absent}, foreign {padding}',{'items':rows},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
