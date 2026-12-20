"""Regression families for hanoi_snapshot: at the halfway move the largest disk just reached its destination and the others are on spare."""
import unittest
from hanoi_snapshot import resolve


def reference_cases():
    for disks in range(1,11):
        half = 1<<(disks-1)
        last = (1<<disks)-1
        req = {'n':disks,'src':'red','spare':'gold','dst':'green','moves':[half-1,half,last]}
        want = [['gold']*(disks-1)+['red'],['gold']*(disks-1)+['green'],['green']*disks]
        yield f'{disks} disks around halfway',req,want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
