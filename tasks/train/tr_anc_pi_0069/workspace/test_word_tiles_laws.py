"""Regression families for word_tiles: unit and double tiles have a closed-form shortest decomposition count."""
import unittest
from word_tiles import resolve


def reference_cases():
    for size in range(13):
        for repeats in (1,2):
            req = {'tiles':['aa']*repeats+['a','','a'], 'label':'a'*size}
            doubles, singles = divmod(size,2)
            shortest = doubles+singles
            # Each possible position of a single "a" yields one distinct shortest split.
            count = doubles+1 if singles else 1
            canonical = ['a']*singles+['aa']*doubles
            yield f'length {size}, double entries {repeats}',req,[shortest,count,canonical]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
