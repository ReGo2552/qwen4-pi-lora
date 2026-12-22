"""Independent domain properties for take_alignment."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from take_alignment import take_alignment as run

BOOK = json.loads(Path(__file__).with_name("take_alignment_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_zero_radius_diagonal(self):
        p={"reference":[0,2,4],"take":[2,1,7],"radius":0,"repeat":99}
        self.assertEqual(run(p),{"cost":6,"path":[[0,0],[1,1],[2,2]]})

    def test_reconstructed_path_reproduces_its_score(self):
        for row in BOOK:
            doc=row["input"];result=run(doc)
            if result is None:continue
            path=result["path"];a,b=doc["reference"],doc["take"]
            self.assertEqual(path[0],[0,0]);self.assertEqual(path[-1],[len(a)-1,len(b)-1])
            cost=sum(abs(a[i]-b[j]) for i,j in path)
            for (i,j),(u,v) in zip(path,path[1:]):
                self.assertIn((u-i,v-j),[(1,0),(0,1),(1,1)])
                if u==i or v==j:cost+=doc["repeat"]
            self.assertEqual(cost,result["cost"])


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'reference': [0, 4], 'take': [0, 0, 4], 'radius': 2, 'repeat': 0}
        expected=[[0, 2], [2, 3]]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("take_alignment.py")),"--take-spans"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'reference': [0, 4], 'take': [0, 0, 4], 'radius': 2, 'repeat': 0}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("take_alignment.py")),"--lines","--take-spans"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[[0, 2], [2, 3]]]*2)
