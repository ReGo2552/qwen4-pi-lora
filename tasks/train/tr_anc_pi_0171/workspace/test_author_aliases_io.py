"""Integration tests for the author aliases batch export."""
import io
import json
import unittest
from pathlib import Path

from author_aliases import main


CATALOG = Path(__file__).with_name("author_aliases_examples.json")
SAMPLES = json.loads(CATALOG.read_text(encoding="utf-8"))


def run(argv, text=""):
    result, errors = io.StringIO(), io.StringIO()
    status = main(argv, io.StringIO(text), result, errors)
    return status, result.getvalue(), errors.getvalue()


class AuthorAliasesInterface(unittest.TestCase):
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

    def test_git_agrees_on_explicit_and_email_only_aliases(self):
        import os,subprocess,tempfile
        with tempfile.TemporaryDirectory() as folder:
            repo=Path(folder);env={**os.environ,"HOME":folder,"GIT_CONFIG_NOSYSTEM":"1"}
            git=lambda *a,body=None:subprocess.check_output(["git","-c","core.hooksPath=/dev/null",*a],cwd=repo,input=body,env=env,text=True)
            git("init","-q")
            mail="copy@local.invalid"
            (repo/".mailmap").write_text("Desk <desk@local.invalid> <copy@local.invalid>\n"
                                          "Ada <ada@local.invalid> Draft <copy@local.invalid>\n",encoding="utf-8")
            raw=[["Draft",mail],["Other",mail],["Draft",mail]]
            contacts=git("check-mailmap","--stdin",body="".join(f"{n} <{e}>\n" for n,e in raw))
            self.assertEqual(contacts.splitlines(),["Ada <ada@local.invalid>","Desk <desk@local.invalid>","Ada <ada@local.invalid>"])
            req={"map":[{"old":[None,mail],"new":["Desk","desk@local.invalid"]},
                        {"old":["Draft",mail],"new":["Ada","ada@local.invalid"]}],"commits":raw}
            from author_aliases import author_aliases
            self.assertEqual(author_aliases(req),[["Ada","ada@local.invalid",2],["Desk","desk@local.invalid",1]])


if __name__ == "__main__":
    unittest.main()
