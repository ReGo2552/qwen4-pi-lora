"""Independent domain properties for quadratic_contours."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from quadratic_contours import quadratic_contours as run

BOOK = json.loads(Path(__file__).with_name("quadratic_contours_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_closed_pair_of_control_points(self):
        shape={"outlines":[[[0,0,False],[3,1,False]]],"offset":[0,0]}
        self.assertEqual(run(shape),[[["M",3,1],["Q",0,0,3,1],["Q",6,2,3,1],["Z"]]])

    def test_translation_commutes_with_every_segment(self):
        for row in BOOK[:4]:
            doc=copy.deepcopy(row["input"]);dx,dy=doc["offset"];doc["offset"]=[dx+2,dy-3]
            shifted=[]
            for contour in row["expected"]:
                segment=[]
                for cmd in contour:
                    segment.append([cmd[0],*[x+(4 if i%2==0 else -6) for i,x in enumerate(cmd[1:])]])
                shifted.append(segment)
            self.assertEqual(run(doc),shifted)


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'outlines': [[[-2, -1, False], [1, 0, False]]], 'offset': [0, 0]}
        expected=['M -0.5 -0.5 Q -2 -1 -0.5 -0.5 Q 1 0 -0.5 -0.5 Z']
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("quadratic_contours.py")),"--path-data"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'outlines': [[[-2, -1, False], [1, 0, False]]], 'offset': [0, 0]}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("quadratic_contours.py")),"--lines","--path-data"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[['M -0.5 -0.5 Q -2 -1 -0.5 -0.5 Q 1 0 -0.5 -0.5 Z']]*2)
