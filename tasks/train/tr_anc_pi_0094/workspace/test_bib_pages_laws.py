"""Regression families for bib_pages: abbreviated ends around decade boundaries join an adjacent single page."""
import unittest
from bib_pages import resolve


def reference_cases():
    for decade in (10,16,23,100):
        for extension in (1,2,4):
            low = 10*decade+8
            end = 10*(decade+1)+extension
            spans = [f'{low}-{extension}',end+1,low-1,low]
            req = {'pages':spans[::-1]}
            yield f'from {low} through next decade +{extension}',req,[[low-1,end+1]]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
