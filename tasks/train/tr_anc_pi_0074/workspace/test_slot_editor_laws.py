"""Regression families for slot_editor: two indivisible short sessions and one long studio block exercise both tie rules."""
import unittest
from slot_editor import resolve


def reference_cases():
    for gap in (0,1,2):
        for clearance in (0,1,3):
            for x,y,z in [(1,2,3),(2,5,4),(1,1,9),(0,3,3)]:
                v = [['L',0,2,x],['R',2+clearance,4+clearance,y],['A',0,4+clearance,z]]
                candidates = [(0,[]),(x,['L']),(y,['R']),(z,['A'])]
                if clearance>=gap: candidates.append((x+y,['L','R']))
                value,ids = min(candidates,key=lambda pair:(-pair[0],len(pair[1]),pair[1]))
                yield f'{gap}/{clearance} weights {x},{y},{z}',{'gap':gap,'slots':v[::-1]},[value,ids]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
