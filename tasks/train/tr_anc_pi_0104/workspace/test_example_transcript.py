"""Public regression suite for example_transcript, covering the API and text adapter."""
import copy
import io
import json
import unittest
from pathlib import Path

from example_transcript import resolve, main, dispatch


def examples():
    path = Path(__file__).with_name('example_transcript_examples.json')
    with path.open(encoding='utf-8') as stream:
        return json.load(stream)


class ReportExamples(unittest.TestCase):
    def setUp(self):
        self.rows = examples()

    def test_examples(self):
        for sample in self.rows:
            with self.subTest(case=sample['case']):
                self.assertEqual(resolve(sample['input']), sample['expected'])

    def test_does_not_consume_input(self):
        for sample in self.rows:
            with self.subTest(case=sample['case']):
                original = sample['input']
                untouched = copy.deepcopy(original)
                resolve(original)
                self.assertEqual(original, untouched)

    def test_second_call_does_not_inherit_the_first(self):
        requests = [s['input'] for s in self.rows]
        first = [resolve(x) for x in requests]
        repeated = [resolve(x) for x in reversed(requests)]
        self.assertEqual(first, list(reversed(repeated)))

    def test_rejects_non_object(self):
        for bad in (42, 'text', None, []):
            with self.subTest(value=bad), self.assertRaises(ValueError):
                resolve(bad)


class CommandEntry(unittest.TestCase):
    def invoke(self, args, data):
        stdout = io.StringIO()
        stderr = io.StringIO()
        code = main(args, source=io.StringIO(data), sink=stdout, errors=stderr)
        return code, stdout.getvalue(), stderr.getvalue()

    def test_single_and_pretty_encode_the_same_report(self):
        first = examples()[0]
        text = json.dumps(first['input'], ensure_ascii=False)
        for flag in ([], ['--pretty']):
            with self.subTest(flag=flag):
                code, body, errors = self.invoke(flag, text)
                self.assertEqual((code, errors), (0, ''))
                self.assertTrue(body.endswith('\n'))
                self.assertEqual(json.loads(body), first['expected'])

    def test_lines_keep_input_order_and_skip_blank_rows(self):
        rows = examples()[::-1]
        data = '\n\n'.join(json.dumps(s['input']) for s in rows)
        code, body, errors = self.invoke(['--lines'], data)
        self.assertEqual(code, 0, errors)
        decoded = [json.loads(line) for line in body.splitlines()]
        self.assertEqual(decoded, [s['expected'] for s in rows])

    def test_lines_stop_after_bad_json(self):
        row = examples()[0]
        good = json.dumps(row['input'], ensure_ascii=False)
        code, body, errors = self.invoke(['--lines'], good+'\n\n{?\n'+good)
        self.assertEqual(code, 2)
        self.assertIn('line 3', errors)
        self.assertEqual(json.loads(body), row['expected'])

    def test_rejects_combining_line_mode_with_indentation(self):
        with self.assertRaises(ValueError):
            dispatch(io.StringIO(), io.StringIO(), lines=True, pretty=True)

    def test_invalid_non_object_has_no_stdout(self):
        for value in ('0', 'null', '[]'):
            code, body, errors = self.invoke([], value)
            self.assertEqual((code, body), (2, ''))
            self.assertIn('JSON object', errors)


if __name__ == '__main__':
    unittest.main()
