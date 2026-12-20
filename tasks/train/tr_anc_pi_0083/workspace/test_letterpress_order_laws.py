"""Regression families for letterpress_order: a long contraction placed after another letter must not sort as a shorter prefix."""
import unittest
from letterpress_order import resolve


def reference_cases():
    for stem,suffix in [('c','h'),('t','s'),('l','j')]:
        word = stem+suffix
        for zero in (True,False):
            alphabet = [stem,'z',word]
            base = [word,stem,'z',word.upper()]
            if zero: base.insert(0,'')
            result = ([''] if zero else []) + [stem,'z',word,word.upper()]
            yield f'{word} contracted, empty={zero}',{'alphabet':alphabet,'entries':base},result


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
