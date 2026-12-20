"""Regression families for page_windows: translating both boxes and their marks preserves relative output coordinates."""
import unittest
from page_windows import resolve


def reference_cases():
    for dx in (-9,0,4):
        for dy in (-3,2):
            media = [dx+7,dy+6,dx,dy]
            crop = [dx+2,dy+1,dx+8,dy+4]
            points = [[dx+2,dy+1],[dx+7,dy+1],[dx+2,dy+4],[dx+4,dy+2]]
            expected = [[0,0,0],[3,2,1]]
            yield f'translation {dx},{dy}',{'media':media,'crop':crop,'marks':points},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
