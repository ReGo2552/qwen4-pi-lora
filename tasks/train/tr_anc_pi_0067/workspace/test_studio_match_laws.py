"""Regression families for studio_match: admission to a single studio equals the best acceptable applicants, not arrival rank."""
import unittest
from studio_match import resolve


def reference_cases():
    for cap in (0,1,2,5):
        for arrivals in ('abc','bca','cba'):
            for ranking in ('bac','cb'):
                order = [x for x in ranking if x in arrivals][:cap]
                req = {'applications':[[x,['closed','unknown','print']] for x in arrivals],
                       'studios':[['closed',0,list(arrivals)],['print',cap,list(ranking)]]}
                result = [[x,'print' if x in order else None] for x in arrivals]
                yield f'cap {cap}, order {arrivals}/{ranking}',req,result


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
