"""Regression families for panel_tree: turning a split several times rotates positions but preserves the child labels and integer remainder."""
import unittest
from panel_tree import resolve


def reference_cases():
    for width,height in ((7,5),(12,4),(3,10)):
        for turns in range(4):
            tree = {'cut':'x','gap':1,'weights':[1,1],'children':['first','second']}
            for t in range(turns): tree={'turn':tree}
            dim = height if turns%2 else width
            first = (dim-1)//2
            second = dim-1-first
            if turns==0: result=[['first',0,0,first,height],['second',first+1,0,second,height]]
            if turns==1: result=[['first',0,0,width,first],['second',0,first+1,width,second]]
            if turns==2: result=[['first',width-first,0,first,height],['second',0,0,second,height]]
            if turns==3: result=[['first',0,height-first,width,first],['second',0,0,width,second]]
            yield f'{width}x{height}, {turns} turns',{'box':[0,0,width,height],'tree':tree},result


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
