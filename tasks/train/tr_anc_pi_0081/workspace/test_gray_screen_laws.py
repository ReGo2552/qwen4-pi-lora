"""Regression families for gray_screen: an exact-threshold pair after a pre-quantized row diffuses in zigzag order."""
import unittest
from gray_screen import resolve


def reference_cases():
    for cols in (2,4,6,8):
        for base in (0,255):
            # Quantization of a solid extreme produces no error. A row of alternating
            # thresholds then reveals its scan direction without vertical error terms.
            top = [base]*cols
            middle = [128]*cols
            yield f'{cols} columns on {base} border',{'pixels':[top,middle]},[str(int(base==255))*cols,'01'*(cols//2)]
            yield f'{cols} columns, scan starts left',{'pixels':[middle]},['10'*(cols//2)]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
