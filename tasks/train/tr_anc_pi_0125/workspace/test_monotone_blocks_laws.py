"""Independent domain properties for monotone_blocks."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from monotone_blocks import monotone_blocks as run

BOOK = json.loads(Path(__file__).with_name("monotone_blocks_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_plateau_is_a_canonical_block(self):
        doc={"rows":[[0,3,1],[1,1,1],[2,2,2]],"decreasing":False}
        self.assertEqual(run(doc),[[0,2,2,1,4]])

    def test_weighted_mass_and_order(self):
        for row in BOOK[:7]:
            doc=row["input"];blocks=run(doc)
            mass=sum(Fraction(n,d)*w for _,_,n,d,w in blocks)
            self.assertEqual(mass,sum(y*w for _,y,w in doc["rows"]))
            vals=[Fraction(b[2],b[3]) for b in blocks]
            self.assertEqual(vals,sorted(set(vals),reverse=doc["decreasing"]))
            self.assertEqual(sum(b[-1] for b in blocks),sum(w for _,_,w in doc["rows"]))


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'rows': [[1, 1, 1], [0, 3, 1], [2, 2, 2]], 'decreasing': False}
        expected=[[-1, 1], [1, 1], [0, 1]]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("monotone_blocks.py")),"--residuals"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'rows': [[1, 1, 1], [0, 3, 1], [2, 2, 2]], 'decreasing': False}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("monotone_blocks.py")),"--lines","--residuals"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[[-1, 1], [1, 1], [0, 1]]]*2)
