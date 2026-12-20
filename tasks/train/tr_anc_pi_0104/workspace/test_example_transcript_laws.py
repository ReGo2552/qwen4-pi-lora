"""Regression families for example_transcript: only empty physical rows end a session; a blank output marker is data."""
import unittest
from example_transcript import resolve


def reference_cases():
    for continuation in ('second','third'):
        for spaces in (1,2,5):
            body = ['noise','>>> first','... '+continuation,'<BLANKLINE>',' '*spaces,'... output','', 'ignored']
            result = [[['first',continuation],['',' '*spaces,'... output']]]
            yield f'{continuation}, {spaces} spaces',{'text':chr(10).join(body)},result


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
