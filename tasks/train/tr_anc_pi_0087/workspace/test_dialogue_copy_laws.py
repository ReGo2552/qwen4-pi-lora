"""Regression families for dialogue_copy: dialogue metadata field boundaries do not split commas inside the payload."""
import unittest
from dialogue_copy import resolve


def reference_cases():
    for commas in (0,1,2,4):
        for indent in ('','  '):
            header = 'Dialogue: '+','.join('f'+str(i) for i in range(9))+','
            payload = indent+'A'+','*commas+'{position}B'+chr(92)+'h'+chr(92)+'N'+'C'
            req = {'lines':['Comment: unused',header+payload,header+'tail']}
            want = [indent+'A'+','*commas+'B'+' '+'\n'+'C','tail']
            yield f'{commas} commas, {len(indent)} initial spaces',req,want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
