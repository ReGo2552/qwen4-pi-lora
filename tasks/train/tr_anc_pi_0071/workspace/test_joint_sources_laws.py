"""Regression families for joint_sources: parallel merge bases survive ancestor pruning even above a common root."""
import unittest
from joint_sources import resolve


def reference_cases():
    for width in range(1,7):
        mids = [f'edition-{i}' for i in range(width)]
        below = [['seed','old'],['old','oldest']]
        roots = [[m,'seed'] for m in mids]
        top = [[tip,m] for tip in ('left','right') for m in mids]
        edges = below+roots+top
        for ordered in (edges,edges[::-1]):
            yield f'{width} parallel bases, first={ordered[0]}',{'parents':ordered,'query':['right','left']},sorted(mids)
            yield f'identity above {width}, first={ordered[0]}',{'parents':ordered,'query':['left','left']},['left']


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
