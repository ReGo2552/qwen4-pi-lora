"""Independent interface round-trips for the stage_mode_index desktop exporter."""
import json
import subprocess
import unittest
from pathlib import Path

HERE = Path(__file__).parent
ENTRY = ['sh', 'stage_mode_index.sh']
CATALOG = HERE / "stage_mode_index_regressions.json"
ROWS = json.loads(CATALOG.read_text(encoding="utf-8"))


def execute(args=(), body=""):
    return subprocess.run(
        ENTRY+list(args),
        input=body,
        cwd=HERE,
        capture_output=True,
        text=True,
        timeout=10,
    )


def as_lines(rows):
    return "\n".join(json.dumps(row["input"], ensure_ascii=False) for row in rows)


class ReviewSheet(unittest.TestCase):
    def assert_records(self, result, rows):
        self.assertEqual(result.returncode, 0, result.stderr)
        output = [json.loads(line) for line in result.stdout.splitlines()]
        self.assertEqual(len(output), len(rows))
        for value, row in zip(output, rows):
            with self.subTest(case=row["label"]):
                self.assertEqual(value, row["expected"])

    def test_published_catalog(self):
        self.assert_records(execute(["--catalog", str(CATALOG)]), ROWS)

    def test_stream_keeps_source_order_and_duplicates(self):
        order = [ROWS[-1],ROWS[0],ROWS[-1],ROWS[1]]
        self.assert_records(execute(["--records"], as_lines(order)), order)

    def test_whitespace_between_values(self):
        rows = [ROWS[1],ROWS[0]]
        text = "\n\n".join(json.dumps(row["input"]) for row in rows)
        self.assert_records(execute(body=text), rows)

    def test_collect_returns_one_array(self):
        rows = ROWS[:3]
        result = execute(["--collect"], as_lines(rows))
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout), [r["expected"] for r in rows])

    def test_empty_collection(self):
        result = execute(["--collect"], "\n")
        self.assertEqual(result.returncode, 0)
        self.assertEqual(json.loads(result.stdout), [])

    def test_unknown_command_has_no_data(self):
        result = execute(["--missing-view"])
        self.assertNotEqual(result.returncode,0)
        self.assertFalse(result.stdout.strip())

    def test_catalog_file_is_read_only(self):
        before = CATALOG.read_bytes()
        execute(["--catalog", str(CATALOG)])
        self.assertEqual(before,CATALOG.read_bytes())

    def test_actual_unmerged_index_keeps_literal_path(self):
        import os,tempfile
        with tempfile.TemporaryDirectory() as folder:
            repo=Path(folder)
            env={**os.environ,"GIT_CONFIG_NOSYSTEM":"1","HOME":folder}
            def git(*args,body=None):
                return subprocess.check_output(["git","-c","core.hooksPath=/dev/null",*args],cwd=repo,input=body,env=env)
            git("init","-q")
            old=git("hash-object","-w","--stdin",body=b"old proof\n").strip().decode()
            new=git("hash-object","-w","--stdin",body=b"new proof\n").strip().decode()
            rows=f"100644 {old} 1\tfold\tpage\0"+"100755 "+new+" 3\tfold\tpage\0"
            git("update-index","-z","--index-info",body=rows.encode("utf-8"))
            listing=git("ls-files","--stage","-z").decode("utf-8")
            request={"listing":listing,"prefer":"theirs"}
            result=execute(body=json.dumps(request))
            self.assertEqual(result.returncode,0,result.stderr)
            self.assertEqual(json.loads(result.stdout),[{"path":"fold\tpage","stages":[1,3],"selected":[new,"exec"]}])


if __name__ == "__main__":
    unittest.main()
