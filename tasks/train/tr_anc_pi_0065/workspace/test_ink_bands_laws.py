"""Regression families for ink_bands: overprinting nested bands is independent of endpoint orientation."""
import unittest
from ink_bands import resolve


def reference_cases():
    for half in (2,4,8):
        width = 4*half
        for backwards in (False,True):
            bottom = [-half,width+half,'ink']
            top = [half,3*half,'foil']
            if backwards:
                bottom[:2] = bottom[1::-1]
                top[:2] = top[1::-1]
            req = {'width':width,'paper':'plain','layers':[bottom,top,[width,width,'noise']]}
            yield f'foil {half} reversed={backwards}',req,[[0,half,'ink'],[half,3*half,'foil'],[3*half,width,'ink']]
            req = {**req,'layers':[top,bottom]}
            yield f'ink covers foil {half} reversed={backwards}',req,[[0,width,'ink']]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
