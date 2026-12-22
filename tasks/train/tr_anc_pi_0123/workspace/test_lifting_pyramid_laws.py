"""Independent domain properties for lifting_pyramid."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from lifting_pyramid import lifting_pyramid as run

BOOK = json.loads(Path(__file__).with_name("lifting_pyramid_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_single_level_worked_example(self):
        self.assertEqual(run({"samples":[4,7,10,12],"levels":1}),
                         {"coarse":[4,11],"bands":[[0,2]]})

    def test_exact_inverse_recovers_negative_samples(self):
        for row in BOOK[:8]:
            data=row["input"];packed=run(data);low=packed["coarse"]
            for hi in packed["bands"]:
                even=[v-(hi[max(0,i-1)]+hi[min(i,len(hi)-1)]+2)//4 for i,v in enumerate(low)]
                pairs=[]
                for i,h in enumerate(hi):
                    pairs.extend([even[i],h+(even[i]+even[min(i+1,len(even)-1)])//2])
                low=pairs+(even[len(hi):] if len(even)>len(hi) else [])
            self.assertEqual(low,data["samples"])


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'samples': [4, 7, 10, 12, 14, 15, 16, 19], 'levels': 2}
        expected=[5, 0, 1, 0, 15, 0, 3, 3]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("lifting_pyramid.py")),"--interleave"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'samples': [4, 7, 10, 12, 14, 15, 16, 19], 'levels': 2}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("lifting_pyramid.py")),"--lines","--interleave"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[5, 0, 1, 0, 15, 0, 3, 3]]*2)
