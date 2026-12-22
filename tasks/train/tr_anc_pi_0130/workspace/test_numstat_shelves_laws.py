"""Independent domain properties for numstat_shelves."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from numstat_shelves import numstat_shelves as run

BOOK = json.loads(Path(__file__).with_name("numstat_shelves_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_rename_splits_the_two_counters(self):
        s="9\t4\t\0drafts/a\0plates/b\tc\0"
        got=run({"records":s,"depth":1})
        self.assertEqual(got["plates"],{"additions":9,"deletions":0,"files":1,"binary":0})
        self.assertEqual(got["drafts"],{"additions":0,"deletions":4,"files":0,"binary":0})

    def test_binary_entry_is_not_a_line_count(self):
        self.assertEqual(run({"records":"-\t-\tart/picture\0","depth":0}),
                         {".":{"additions":0,"deletions":0,"files":1,"binary":1}})

    def test_nul_rename_from_real_git(self):
        import os,subprocess,tempfile
        with tempfile.TemporaryDirectory() as root:
            repo=Path(root)
            env={**os.environ,"GIT_CONFIG_NOSYSTEM":"1","HOME":root}
            def git(*args):
                return subprocess.check_output(["git","-c","user.name=Proof","-c","user.email=proof@example.invalid",
                    "-c","commit.gpgsign=false","-c","core.hooksPath=/dev/null",*args],cwd=repo,env=env)
            git("init","-q");(repo/"old").mkdir();(repo/"new").mkdir()
            src=repo/"old"/"index.txt";dst=repo/"new"/"renamed\tproof"
            rows=[f"Notebook entry number {i:03d}." for i in range(24)]
            src.write_text("\n".join(rows)+"\n",encoding="utf-8")
            git("add","--","old/index.txt");git("commit","-qm","fixture")
            src.rename(dst);rows[2]="Amended entry";rows.append("Editorial note")
            dst.write_text("\n".join(rows)+"\n",encoding="utf-8");git("add","-A")
            stream=git("diff","--cached","--numstat","-z","-M30%","HEAD").decode("utf-8")
            self.assertIn("\t\0",stream)
            self.assertEqual(run({"records":stream,"depth":1}),{
                "old":{"additions":0,"deletions":1,"files":0,"binary":0},
                "new":{"additions":2,"deletions":0,"files":1,"binary":0}})
