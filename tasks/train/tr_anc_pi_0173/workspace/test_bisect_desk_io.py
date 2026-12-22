"""Integration tests for the bisect desk batch export."""
import io
import json
import unittest
from pathlib import Path

from bisect_desk import main


CATALOG = Path(__file__).with_name("bisect_desk_examples.json")
SAMPLES = json.loads(CATALOG.read_text(encoding="utf-8"))


def run(argv, text=""):
    result, errors = io.StringIO(), io.StringIO()
    status = main(argv, io.StringIO(text), result, errors)
    return status, result.getvalue(), errors.getvalue()


class BisectDeskInterface(unittest.TestCase):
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

    def test_actual_revision_chain_inside_temp_repository(self):
        import os,subprocess,tempfile
        with tempfile.TemporaryDirectory() as folder:
            env={**os.environ,"HOME":folder,"GIT_CONFIG_NOSYSTEM":"1"}
            def git(*argv):
                return subprocess.check_output(["git","-c","core.hooksPath=/dev/null","-c","user.name=Test",
                        "-c","user.email=fixture@example.invalid","-c","commit.gpgsign=false",*argv],cwd=folder,env=env,text=True)
            git("init","-q");ids=[]
            for i in range(7):
                git("commit","--allow-empty","-qm",f"checkpoint number {i}")
                ids.append(git("rev-parse","HEAD").strip())
            lines=[row.split() for row in git("rev-list","--parents","HEAD").splitlines()]
            graph={p[0]:p[1:] for p in lines}
            from bisect_desk import bisect_desk
            got=bisect_desk({"parents":graph,"good":[ids[0]],"bad":ids[-1],"skip":[ids[4]]})
            self.assertEqual(got,{"open":sorted(ids[1:]),"next":ids[3]})


if __name__ == "__main__":
    unittest.main()
