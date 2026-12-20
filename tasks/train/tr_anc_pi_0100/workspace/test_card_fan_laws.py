"""Regression families for card_fan: an alternating two-pocket deck is collected in reverse insertion order per pocket."""
import unittest
from card_fan import resolve


def reference_cases():
    for count in range(2,8):
        for offset in (-1,0,1):
            cards = list(range(1,count+1))
            odd = cards[::2]
            even = cards[1::2]
            first,second = (odd,even) if offset%2==0 else (even,odd)
            query = {'pattern':['blue','red'],'offset':offset,'cards':cards,'pick':['blue','red','blue']}
            yield f'{count} cards, offset {offset}',query,[first[::-1]+second[::-1],0]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
