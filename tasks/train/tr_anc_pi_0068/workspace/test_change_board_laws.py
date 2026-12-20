"""Regression families for change_board: a connection landing before a direct service must still respect transfer slack."""
import unittest
from change_board import resolve


def reference_cases():
    for start in (0,3):
        for change in (0,1,2):
            for pause in (0,1,3):
                edges = [['A','C',start+1,start+10,'slow'],
                         ['A','B',start,start+2,'first'],
                         ['B','C',start+2+pause,start+5+pause,'fast']]
                route = [start+5+pause,['first','fast']] if pause>=change else [start+10,['slow']]
                for reverse in (False,True):
                    ask = {'from':'A','goal':'C','start':start,'change':change,'rides':edges[::-1] if reverse else edges}
                    yield f'from {start}, change {change}, pause {pause}, reversed={reverse}',ask,route


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
