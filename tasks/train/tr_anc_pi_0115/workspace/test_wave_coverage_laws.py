"""Regression families for wave_coverage: splitting known/high time at corrected boundaries preserves durations on large clocks."""
import unittest
from wave_coverage import resolve


def reference_cases():
    for base in (0,10,10**8):
        for run in (1,3,7):
            changes = [[base+1,'wire',0],[base+1,'wire',1],[base+1+run,'wire',0],[base+3+run,'wire',None]]
            request = {'start':base,'end':base+10+run,'wires':['wire','absent'],'changes':changes}
            yield f'epoch {base} pulse {run}',request,[[run,run+2],[0,0]]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
