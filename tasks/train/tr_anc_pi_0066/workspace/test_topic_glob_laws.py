"""Regression families for topic_glob: a variable-depth wildcard and a one-character segment interact independently."""
import unittest
from topic_glob import resolve


def reference_cases():
    for depth in range(7):
        middle = [f'group-{i}' for i in range(depth)]
        for suffix in ('','x','xy'):
            matching = len(suffix)==1
            data = {'pattern':['root','**','a?','tail'], 'paths':[
                ['root']+middle+['a'+suffix,'tail'],
                ['root']+middle+['a'+suffix,'tail','extra'],
                ['other']+middle+['a'+suffix,'tail']
            ]}
            yield f'{depth} groups, suffix length {len(suffix)}',data,[matching,False,False]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
