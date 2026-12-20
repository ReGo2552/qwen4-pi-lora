"""Regression families for shingle_diff: constant-word paragraphs have known bigram multiplicities after resets."""
import unittest
from shingle_diff import resolve


def reference_cases():
    for first in (1,2,4):
        for last in (1,3,5):
            a = [' '.join(['a']*first),'',' '.join(['A']*last)]
            for n in (1,3):
                b = ['A']*n
                left = first+last-2
                right = n-1
                yield f'paragraphs {first}+{last}, peer {n}',{'a':a,'b':b},[min(left,right),max(left,right)]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
