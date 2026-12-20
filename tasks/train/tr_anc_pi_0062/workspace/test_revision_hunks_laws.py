"""Regression families for revision_hunks: unambiguous edit islands and tied transpositions carry old/new cursors."""
import unittest
from revision_hunks import resolve


def reference_cases():
    for length in range(5):
        head = [f'header {i}' for i in range(length)]
        for gap in (1,2,4):
            keep = [f'keep {i}' for i in range(gap)]
            before = head+['lost ']+keep+['a','b']
            after = head+['gain','extra']+keep+['b','a']
            expected = [
                [length,length,['lost '],['gain','extra']],
                [length+1+gap,length+2+gap,['a'],[]],
                [length+3+gap,length+3+gap,[],['a']]
            ]
            for ending in ('\n','\r\n'):
                req = {'before':[s+ending for s in before],'after':after}
                yield f'header {length} gap {gap} ending {ending!r}',req,expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
