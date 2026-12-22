"""Independent domain properties for hex_floor_log."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from hex_floor_log import hex_floor_log as run

BOOK = json.loads(Path(__file__).with_name("hex_floor_log_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_toggle_pair_and_single_death(self):
        self.assertEqual(run({"routes":[[],[]],"days":3}),{"counts":[0,0,0,0],"dark":[]})
        self.assertEqual(run({"routes":[[]],"days":1}),{"counts":[1,0],"dark":[]})

    def test_translation_preserves_neighbour_counts(self):
        for row in BOOK[:4]:
            doc=copy.deepcopy(row["input"])
            doc["routes"]=[["sw"]+r for r in doc["routes"]]
            new=run(doc);old=row["expected"]
            self.assertEqual(new["counts"],old["counts"])
            self.assertEqual(new["dark"],[[q-1,r+1] for q,r in old["dark"]])


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'routes': [['nw'], ['e']], 'days': 0}
        expected=[-1, -1, 1, 0]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("hex_floor_log.py")),"--screen-bounds"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'routes': [['nw'], ['e']], 'days': 0}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("hex_floor_log.py")),"--lines","--screen-bounds"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[-1, -1, 1, 0]]*2)
