"""Regression families for generator_map: yield inside a nested class is not a yield in its factory function."""
import unittest
from generator_map import resolve


def reference_cases():
    for name in ('Sketch','Paper','Ink'):
        for flavor in ('def','async def'):
            src = ['def factory():','    class '+name+':','        '+flavor+' samples(self):','            yield self','    return '+name]
            kind = 'generator' if flavor=='def' else 'async-generator'
            expected = [['factory','function'],['factory.'+name+'.samples',kind]]
            yield name+'/'+flavor,{'source':chr(10).join(src)},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
