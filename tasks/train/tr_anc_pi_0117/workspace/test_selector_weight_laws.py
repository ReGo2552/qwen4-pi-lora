"""Regression families for selector_weight: a specificity winner is one actual alternative, not a coordinate-by-coordinate composite."""
import unittest
from selector_weight import resolve


def reference_cases():
    for attributes in (1,2,4):
        for tags in (1,3):
            options = [['id'],['attr']*attributes+['type']*tags]
            for keyword in ('is','not','where'):
                expr = ['class',[keyword,options],'type']
                want = [0,1,1] if keyword=='where' else [1,1,1]
                yield f'{keyword} with {attributes} attrs and {tags} types',{'selectors':[expr]},[want]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
