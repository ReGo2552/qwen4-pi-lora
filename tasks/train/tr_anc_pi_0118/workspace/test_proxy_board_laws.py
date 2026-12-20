"""Regression families for proxy_board: equal ceilings reward the participant first to reach the final ceiling, not the first bidder."""
import unittest
from proxy_board import resolve


def reference_cases():
    for reserve in (1,5,9):
        for step in (1,3,8):
            top = reserve+2
            offers = [['first',reserve],['later',top],['first',top],['first',reserve]]
            wanted = [['first',reserve],['later',min(top,reserve+step)],['later',top],['later',top]]
            yield f'reserve {reserve} step {step}',{'reserve':reserve,'step':step,'bids':offers},wanted


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
