"""Regression families for sample_linkage: three samples with a designated close pair have an exactly known final mean."""
import unittest
from sample_linkage import resolve


def reference_cases():
    for pair in ((0,1),(0,2),(1,2)):
        labels = ['birch','cedar','oak']
        i,j = pair
        k = next(x for x in range(3) if x not in pair)
        for x,y in ((4,8),(3,4),(5,5)):
            distances = [[labels[j],labels[i],1],[labels[k],labels[i],x],[labels[j],labels[k],y]]
            import fractions
            mean = fractions.Fraction(x+y,2)
            joined = sorted([labels[i],labels[j]])
            final = sorted([joined,[labels[k]]])
            want = [[[labels[i]],[labels[j]],[1,1]], final+[[mean.numerator,mean.denominator]]]
            yield f'pair {pair} other distances {x}/{y}',{'items':labels,'distances':distances},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
