"""Regression families for continuation_rows: newlines internal to a bracket group span a single logical statement."""
import unittest
from continuation_rows import resolve


def reference_cases():
    for count in (1,2,4,8):
        for prefix in ([],['# caption','']):
            lines = prefix+['items = [']+['    3,']*count+[']','next_item = 4']
            first = len(prefix)+1
            finish = first+count+1
            wanted = [[first,finish],[finish+1,finish+1]]
            yield f'{count} data lines after {len(prefix)} decorative lines',{'source':chr(10).join(lines)},wanted


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
