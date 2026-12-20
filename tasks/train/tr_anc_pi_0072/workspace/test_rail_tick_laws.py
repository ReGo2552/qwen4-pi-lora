"""Regression families for rail_tick: a stopped last cart propagates through the entire proposal chain; an unblocked cycle rotates."""
import unittest
from rail_tick import resolve


def reference_cases():
    for size in range(2,9):
        positions = [f'pos-{i}' for i in range(size)]
        moves = positions[1:]+['exit']
        scenarios = [
            ('free',moves,[],moves),
            ('closed',moves,['exit'],positions),
            ('still',positions[1:]+[None],[],positions),
            ('rotation',positions[1:]+[positions[0]],[],positions[1:]+[positions[0]])
        ]
        for kind,aim,blocked,want in scenarios:
            yield f'chain {size}: {kind}',{'places':positions,'aim':aim,'blocked':blocked},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
