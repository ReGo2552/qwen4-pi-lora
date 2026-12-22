"""Independent domain properties for ordinal_ice."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from ordinal_ice import ordinal_ice as run

BOOK = json.loads(Path(__file__).with_name("ordinal_ice_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_removed_entry_is_not_a_vote(self):
        data={"judges":[["X","A","B"],["B","X","A"],["A","B","X"]],"scratched":["X"]}
        self.assertEqual(run(data),[["A",1,2,2],["B",2,3,5]])

    def test_anonymous_panel_permutations_preserve_results(self):
        for row in BOOK[:5]:
            doc=copy.deepcopy(row["input"]);doc["judges"].reverse()
            self.assertEqual(run(doc),row["expected"])


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'judges': [['A', 'B', 'C'], ['B', 'A', 'C']], 'scratched': []}
        expected=[['A', 1], ['B', 1], ['C', 3]]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("ordinal_ice.py")),"--place-cards"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'judges': [['A', 'B', 'C'], ['B', 'A', 'C']], 'scratched': []}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("ordinal_ice.py")),"--lines","--place-cards"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[['A', 1], ['B', 1], ['C', 3]]]*2)
