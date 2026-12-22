"""Integration tests for the trailer tail batch export."""
import io
import json
import unittest
from pathlib import Path

from trailer_tail import main


CATALOG = Path(__file__).with_name("trailer_tail_examples.json")
SAMPLES = json.loads(CATALOG.read_text(encoding="utf-8"))


def run(argv, text=""):
    result, errors = io.StringIO(), io.StringIO()
    status = main(argv, io.StringIO(text), result, errors)
    return status, result.getvalue(), errors.getvalue()


class TrailerTailInterface(unittest.TestCase):
    def test_default_prints_a_single_document(self):
        status, result, errors = run([], json.dumps(SAMPLES[0]["input"]))
        self.assertEqual((status, errors), (0, ""))
        self.assertEqual(json.loads(result), SAMPLES[0]["expected"])
        self.assertTrue(result.endswith("\n"))

    def test_mixed_spool_including_blank_line(self):
        entries = [SAMPLES[-1], SAMPLES[0], SAMPLES[-1]]
        body = "\n\n".join(json.dumps(row["input"]) for row in entries)
        status, result, errors = run(["--lines"], body)
        self.assertEqual((status, errors), (0, ""))
        self.assertEqual([json.loads(s) for s in result.splitlines()],
                         [row["expected"] for row in entries])

    def test_bad_line_keeps_preceding_success(self):
        content = json.dumps(SAMPLES[1]["input"]) + "\n\n{\n"
        status, result, err = run(["--lines"], content)
        self.assertNotEqual(status, 0)
        self.assertIn("line 3:", err)
        self.assertEqual(json.loads(result), SAMPLES[1]["expected"])

    def test_empty_selection_stream(self):
        self.assertEqual(run(["--lines"], " \n\n"), (0, "", ""))

    def test_selection_preserves_duplicate_labels(self):
        rows = [SAMPLES[-1], SAMPLES[0], SAMPLES[-1]]
        args = ["--catalog", str(CATALOG)]
        for row in rows:
            args.extend(["--label", row["label"]])
        status, text, _ = run(args)
        self.assertEqual(status, 0)
        self.assertEqual(json.loads(text),
                         [{"label": r["label"], "result": r["expected"]} for r in rows])

    def test_unknown_selection_is_atomic(self):
        args = ["--catalog", str(CATALOG), "--label", SAMPLES[0]["label"], "--label", "not-a-print"]
        status, text, errors = run(args)
        self.assertEqual(text, "")
        self.assertNotEqual(status, 0)
        self.assertIn("not-a-print", errors)

    def test_label_requires_a_catalog(self):
        status, text, errors = run(["--label", "sample"])
        self.assertNotEqual(status, 0)
        self.assertEqual(text, "")
        self.assertIn("--catalog", errors)

    def test_git_interpret_trailers_for_simple_folded_value(self):
        import os,subprocess,tempfile
        message="Title\n\nBody: ignored\n\nAck: one\n  and two\nAck: three\n"
        with tempfile.TemporaryDirectory() as folder:
            result=subprocess.run(["git","-c","trailer.separators=:","interpret-trailers","--parse"],cwd=folder,
                env={**os.environ,"HOME":folder,"GIT_CONFIG_NOSYSTEM":"1"},input=message,text=True,capture_output=True,check=True)
        parsed=[v.partition(":")[2].strip() for v in result.stdout.splitlines()]
        self.assertEqual(parsed,["one and two","three"])
        from trailer_tail import trailer_tail
        self.assertEqual(trailer_tail({"message":message,"keys":["ack"]}),[parsed])


if __name__ == "__main__":
    unittest.main()
