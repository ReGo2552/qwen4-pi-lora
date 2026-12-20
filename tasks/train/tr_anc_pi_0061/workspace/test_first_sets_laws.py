"""Regression families for first_sets: nullable chain and productivity are independent dimensions."""
import unittest
from first_sets import resolve


def reference_cases():
    for depth in range(1,9):
        names = [f'R{i}' for i in range(depth)]
        edges = [[a,[b]] for a,b in zip(names,names[1:])]
        for optional in (False,True):
            tail = [[names[-1],['leaf']]]
            if optional:
                tail += [[names[-1],[]]]
            rules = edges+tail
            for direction in (rules,list(reversed(rules))):
                request = {'rules':direction,'queries':[[names[0]],[names[0],'tail']]}
                words = ['leaf','tail'] if optional else ['leaf']
                yield f'chain {depth} nullable={optional} first={direction[0][0]}',request,[[optional,['leaf']],[False,words]]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
