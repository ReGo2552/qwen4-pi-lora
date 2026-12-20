"""Regression families for note_cleanup: Git cleans each note independently and respects the selected marker."""
import unittest
from note_cleanup import resolve


def reference_cases():
    for mark in (';','!','#'):
        for white in ('','  '):
            lines = [mark+'discarded','caption'+white,'','',' ','other'+white,'']
            req = {'marker':mark,'notes':['',chr(10).join(lines)]}
            yield f'marker {mark} trailing spaces {len(white)}',req,[[],['caption','','other']]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
