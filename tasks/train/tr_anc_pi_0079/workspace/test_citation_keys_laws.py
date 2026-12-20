"""Regression families for citation_keys: author/year suffix ordering is determined by titles, even with shuffled identifiers."""
import unittest
from citation_keys import resolve


def reference_cases():
    for width in (2,3,5):
        for reverse in (False,True):
            records=[]
            expected=[]
            for i in range(width):
                key = f'id-{width-i}'
                author = ['AL FA','al  fa'][i%2]
                records.append([key,author,7,f'{i:03}'])
                expected.append([key,' '.join(author.split())+' 7'+chr(ord('a')+i)])
            if reverse:
                records.reverse()
                expected.reverse()
            yield f'{width} titles reverse={reverse}',{'records':records},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
