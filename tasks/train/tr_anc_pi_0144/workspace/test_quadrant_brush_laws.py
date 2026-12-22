"""Independent domain properties for quadrant_brush."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from quadrant_brush import quadrant_brush as run

BOOK = json.loads(Path(__file__).with_name("quadrant_brush_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_dab_inside_a_constant_and_restore_it(self):
        doc={"tree":"blue","ops":[[[1],"pink"]]}
        self.assertEqual(run(doc)["tree"],["blue","pink","blue","blue"])
        doc["ops"].append([[1],"blue"])
        self.assertEqual(run(doc),{"tree":"blue","leaves":[[[],"blue"]]})

    def test_equal_subtrees_are_not_collapsible_unless_constant(self):
        node=["A","A","B","A"]
        doc={"tree":[node,node,node,node],"ops":[]}
        self.assertEqual(run(doc)["tree"],[node]*4)
        self.assertEqual(len(run(doc)["leaves"]),16)


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'tree': ['A', ['A', 'B', 'A', 'A'], 'C', 'D'], 'ops': [], 'addresses': [[], [1], [1, 1], [0, 2, 2], [2]]}
        expected=[None, None, 'B', 'A', 'C']
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("quadrant_brush.py")),"--lookup"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'tree': ['A', ['A', 'B', 'A', 'A'], 'C', 'D'], 'ops': [], 'addresses': [[], [1], [1, 1], [0, 2, 2], [2]]}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("quadrant_brush.py")),"--lines","--lookup"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[None, None, 'B', 'A', 'C']]*2)
