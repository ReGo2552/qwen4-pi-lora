"""Regression families for scope_outline: shadowing depth changes resolution while lexical identity stays case-sensitive."""
import unittest
from scope_outline import resolve


def reference_cases():
    for depth in range(1,7):
        lines = ['let Name']
        expected = []
        for frame in range(depth):
            lines += ['open','let Name','let Name','use Name','use name']
            expected += [['Name',2+frame],['name',None]]
        for frame in reversed(range(depth)):
            lines += ['close','use Name']
            expected += [['Name',frame+1]]
        yield f'{depth} nested redeclarations',{'lines':lines},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
