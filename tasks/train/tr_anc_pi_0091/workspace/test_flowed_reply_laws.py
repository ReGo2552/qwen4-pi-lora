"""Regression families for flowed_reply: a signature always stands alone, even at matching prefix depth and with trailing space."""
import unittest
from flowed_reply import resolve


def reference_cases():
    for depth in range(3):
        prefix = '>'*depth
        for strips in (False,True):
            for indent in (1,3):
                lines = [prefix+' '*indent+'a ', prefix+' b',prefix+' -- ',prefix+'  z']
                word = ' '*(indent-1)+'a'+('' if strips else ' ')+'b'
                want = [[depth,word],[depth,'-- '],[depth,' z']]
                yield f'{depth} quote marks, delsp={strips}, indent={indent}',{'lines':lines,'delsp':strips},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
