"""Regression families for soft_breaks: an inserted optional break is invisible when a word fits but can split the same word at narrower widths."""
import unittest
from soft_breaks import resolve


def reference_cases():
    for first in (1,2,3):
        for trailing in (2,3,4):
            word = 'a'*first+chr(173)+'b'*trailing
            narrow = first+1
            rows = ['a'*first+'-']+['b'*min(narrow,trailing-i) for i in range(0,trailing,narrow)]
            yield f'break {first}/{trailing}',{'word':word,'width':narrow},rows
            yield f'keep intact {first}/{trailing}',{'word':word,'width':first+trailing},['a'*first+'b'*trailing]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
