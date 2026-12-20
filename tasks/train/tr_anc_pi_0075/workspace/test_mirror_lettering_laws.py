"""Regression families for mirror_lettering: the cheapest letter to repeat is not always the solution with fewest insertions."""
import unittest
from mirror_lettering import resolve


def reference_cases():
    for repeats in (2,3,4):
        text = 'a'+'b'*repeats
        for p,q in ((9,1),(0,1),(6,2),(1,0),(2,2)):
            by_a = 'a'+'b'*repeats+'a'
            by_b = 'b'*repeats+'a'+'b'*repeats
            options = [(p,len(by_a),by_a,list(range(repeats+1))),
                       (repeats*q,len(by_b),by_b,list(range(repeats,2*repeats+1)))]
            cost,_,chosen,where = min(options)
            yield f'{repeats} repeats, costs {p}/{q}',{'text':text,'costs':{'a':p,'b':q}},[cost,chosen,where]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
