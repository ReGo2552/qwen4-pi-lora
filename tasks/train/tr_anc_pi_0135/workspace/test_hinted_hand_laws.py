"""Independent domain properties for hinted_hand."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from hinted_hand import hinted_hand as run

BOOK = json.loads(Path(__file__).with_name("hinted_hand_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_constraint_can_be_feasible_locally_but_not_globally(self):
        doc={"stock":[["R",1,1],["B",1,2]],"size":3,"hints":[["color","B",[0]]]}
        self.assertEqual(run(doc),[[],[],[]])

    def test_global_copy_budget_forces_an_unhinted_slot(self):
        doc={"stock":[["R",1,1],["R",2,1],["B",2,1]],"size":3,
             "hints":[["rank",1,[0]],["color","B",[2]]]}
        self.assertEqual(run(doc),[[["R",1]],[["R",2]],[["B",2]]])


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'stock': [['R', 1, 1], ['B', 1, 2]], 'size': 3, 'hints': [['color', 'B', [0]]]}
        expected=None
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("hinted_hand.py")),"--forced-cards"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'stock': [['R', 1, 1], ['B', 1, 2]], 'size': 3, 'hints': [['color', 'B', [0]]]}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("hinted_hand.py")),"--lines","--forced-cards"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[None]*2)
