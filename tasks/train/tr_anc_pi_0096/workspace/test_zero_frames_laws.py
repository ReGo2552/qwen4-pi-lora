"""Regression families for zero_frames: a frame retains its meaning at every possible chunk split."""
import unittest
from zero_frames import resolve


def reference_cases():
    for left in (1,7,42):
        for right in (1,2):
            payload = [2,left,1,2,right,0,3]
            for position in range(len(payload)+1):
                chunks = [payload[:position],[],payload[position:]]
                expected = [[left,0,0,right]]
                yield f'{left}/{right}, cut {position}',{'chunks':chunks},expected


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
