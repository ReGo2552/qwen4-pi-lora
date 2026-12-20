"""Regression families for merge_tokens: the highest-priority pair present now wins even when a duplicate rule appears later."""
import unittest
from merge_tokens import resolve


def reference_cases():
    for length in (1,2,3,6):
        word = 'abc'*length
        for duplicate in (True,False):
            rules = [['a','b'],['b','c']]
            if duplicate: rules.append(['a','b'])
            req = {'merges':rules,'words':[word,'','c']}
            answer = [['ab','c']*length,[],['c']]
            yield f'{length} triples repeated-rule={duplicate}',req,answer


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
