"""Regression families for measure_notes: complete sign-setting transition table and separation of staves and bars."""
import unittest
from measure_notes import resolve


def reference_cases():
    # Engraver's proof table: rows are the previous written/key state;
    # columns are the three explicit marks and an unwritten note.
    table = {
        -1: ['(♭)', '♮', '♮♯', ''],
         0: ['♭', '(♮)', '♯', ''],
         1: ['♮♭', '♮', '(♯)', ''],
    }
    marks = ['b', 'n', '#', None]
    for before, want in table.items():
        for i, mark in enumerate(marks):
            request = {'key': {'C': before}, 'events': [['C', 4, mark]]}
            yield 'proof cell %s:%s' % (before, i), request, [want[i]]

    # Put the same explicit mark on two distinct staff positions. Both
    # must be required; a third occurrence on the first is cautionary.
    for other in (['D', 3], ['E', 2], ['E', 5]):
        for mark, glyph in [('b', '♭'), ('#', '♯')]:
            notes = [['E', 3, mark], [*other, mark], ['E', 3, None],
                     ['E', 3, mark], '|', ['E', 3, mark], [*other, mark]]
            yield '%s independent of %s' % (mark, other), {'key': {}, 'events': notes}, [
                glyph, glyph, '', '(' + glyph + ')', glyph, glyph]

    for key, paired_mark, change_mark, double, repeat in [
        (1, '#', 'b', '♮♭', '(♯)'), (-1, 'b', '#', '♮♯', '(♭)')]:
        for bars in (1, 2, 4):
            events = [['A', 1, change_mark], *(['|'] * bars),
                      ['A', 1, None], ['A', 1, paired_mark]]
            yield '%s restored by %s bars' % (key, bars), {'key': {'A': key}, 'events': events}, [double, '', repeat]


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
