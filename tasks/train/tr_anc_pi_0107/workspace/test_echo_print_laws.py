"""Regression families for echo_print: later cancellation affects the unclamped mixed accumulator, not a saturated intermediate."""
import unittest
from echo_print import resolve


def reference_cases():
    for signal in (20000,21000,23000):
        for delay in (1,2):
            samples = [signal]*(delay+1)
            taps = [[0,2],[delay,-1],[9,4],[9,-4]]
            expected = [32767]*delay+[signal]+[-signal]*delay
            yield f'signal {signal}, echo {delay}',{'samples':samples,'taps':taps},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
