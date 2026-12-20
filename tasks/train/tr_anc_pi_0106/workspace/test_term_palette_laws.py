"""Regression families for term_palette: exact cube primaries and equidistant interior greys have predictable codes."""
import unittest
from term_palette import resolve


def reference_cases():
    for i,level in enumerate((95,135,175,215,255),1):
        for grey_index in (0,1,2,3,4):
            halfway = 13+10*grey_index
            samples = [[level,0,0],[0,level,0],[0,0,level],[halfway]*3]
            want = [16+36*i,16+6*i,16+i,232+grey_index]
            yield f'cube coordinate {i}, grey tie {grey_index}',{'rgb':samples},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
