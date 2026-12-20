"""Regression families for wheel_tags: compressed tags cover a Cartesian rectangle, independent of how components are ordered."""
import unittest
from wheel_tags import resolve


def reference_cases():
    for python in ('p','q','s'):
        for abi in ('none','a'):
            for plat in ('box','flat','phone'):
                best = f'{python}-{abi}-{plat}'
                asks = {'wheels':[['common','p-none-any'],['multi','p.q-a.none-box.flat']],
                        'supports':[best,'p-none-any']}
                expected = 'multi' if python in ('p','q') and plat in ('box','flat') else 'common'
                yield f'{python}/{abi}/{plat}',asks,expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
