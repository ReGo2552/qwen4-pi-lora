"""Independent domain properties for gesture_lattice."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from gesture_lattice import gesture_lattice as run

BOOK = json.loads(Path(__file__).with_name("gesture_lattice_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_exhaustive_small_lattice(self):
        from itertools import product
        for case in BOOK[:5]:
            doc=case["input"];arcs={}
            for src,dst,w in doc["arcs"]:
                arcs[src,dst]=max(arcs.get((src,dst),w),w)
            choices=[]
            for path in product(doc["states"],repeat=len(doc["emit"])):
                if any(edge not in arcs for edge in zip(path,path[1:])):continue
                val=doc["start"][path[0]]+sum(row[k] for row,k in zip(doc["emit"],path))
                val+=sum(arcs[e] for e in zip(path,path[1:]))
                choices.append((-val,path))
            if choices:
                cost,winner=min(choices)
                self.assertEqual(run(doc),[-cost,list(winner)])
            else:self.assertIsNone(run(doc))


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'states': ['a', 'b'], 'start': {'a': 0}, 'arcs': [['a', 'a', 0], ['a', 'b', 0], ['b', 'b', 0], ['b', 'a', 0]], 'emit': [{'a': 3, 'b': 0}, {'a': 0, 'b': 4}, {'a': 0, 'b': 4}, {'a': 3, 'b': 0}]}
        expected=[['a', 0, 1], ['b', 1, 3], ['a', 3, 4]]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("gesture_lattice.py")),"--state-runs"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'states': ['a', 'b'], 'start': {'a': 0}, 'arcs': [['a', 'a', 0], ['a', 'b', 0], ['b', 'b', 0], ['b', 'a', 0]], 'emit': [{'a': 3, 'b': 0}, {'a': 0, 'b': 4}, {'a': 0, 'b': 4}, {'a': 3, 'b': 0}]}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("gesture_lattice.py")),"--lines","--state-runs"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[['a', 0, 1], ['b', 1, 3], ['a', 3, 4]]]*2)
