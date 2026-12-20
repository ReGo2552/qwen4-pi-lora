"""Regression families for git_flags: lookups preserve key multiplicity as well as duplicate declarations."""
import unittest
from git_flags import resolve


def reference_cases():
    for entries in (['on'],['off','YES'],['no','true','0']):
        for copies in (1,2,3):
            cfg = '[Desk]'+chr(10)+''.join(' active = '+v+chr(10) for v in entries)
            queries = ['desk.active']*copies+['desk.other']
            bools = [x.lower() in ('true','on','yes','1') for x in entries]
            yield f'entries {entries} repeated query {copies}',{'config':cfg,'keys':queries},[bools]*copies+[[]]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
