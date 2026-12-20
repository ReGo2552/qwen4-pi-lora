"""Regression families for bishop_view: distance to the first blocker controls every square visible from a corner."""
import unittest
from bishop_view import resolve


def reference_cases():
    for first in range(1,7):
        for friend in (False,True):
            rows = []
            for rank in reversed(range(8)):
                if rank==0: row='B7'
                elif rank==first:
                    sign = 'P' if friend else 'p'
                    row = str(first)+sign+(str(7-first) if first<7 else '')
                else: row='8'
                rows.append(row)
            stop = first-1 if friend else first
            view = [chr(97+i)+str(i+1) for i in range(1,stop+1)]
            yield f'blocker {first}, friend={friend}',{'board':'/'.join(rows),'at':'a1'},view


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
