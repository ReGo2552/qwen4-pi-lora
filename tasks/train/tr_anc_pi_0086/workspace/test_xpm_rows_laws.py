"""Regression families for xpm_rows: symbols containing spaces are not delimiters and incomplete rows invalidate the whole row."""
import unittest
from xpm_rows import resolve


def reference_cases():
    for width in (2,3,4):
        a = ' '*(width-1)+'x'
        b = 'x'+' '*(width-1)
        transparent = '.'*width
        for length in (0,1,3):
            row = (a+b)*length + transparent
            req = {'cpp':width,'palette':[[a,'blue'],[b,'red'],[transparent,'None']],
                   'rows':[row,row+'?',row[:-width]], 'fallback':'unknown'}
            colors = ['blue','red']*length
            yield f'cpp={width}, repeated pairs={length}',req,[colors+[None],None,colors]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
