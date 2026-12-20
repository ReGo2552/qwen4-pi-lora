"""Regression families for build_variants: standalone extras remain separate even across repeated partial declarations."""
import unittest
from build_variants import resolve


def reference_cases():
    for name in ('lint','unit','local'):
        for times in (1,2,4):
            axes = [['mode',['normal','old']],['group',[1,2]]]
            excluded = [{'mode':'old'}]
            new = [{'mode':name,'i':i} for i in range(times)]
            req = {'axes':axes,'exclude':excluded,'extras':new+[{'workers':1}]}
            expected = [{'mode':'normal','group':g,'workers':1} for g in (1,2)]+new
            yield f'standalone {name}, {times} overlays',req,expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
