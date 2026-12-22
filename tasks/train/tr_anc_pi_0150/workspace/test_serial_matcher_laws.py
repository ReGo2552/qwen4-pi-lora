"""Independent domain properties for serial_matcher."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from serial_matcher import serial_matcher as run

BOOK = json.loads(Path(__file__).with_name("serial_matcher_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_chunk_boundaries_including_empty_chunks(self):
        doc={"needle":"aba","chunks":["ab","","aba"]}
        self.assertEqual(run(doc),{"starts":[0,2],"tails":[2,2,1]})

    def test_reported_offsets_match_direct_substrings(self):
        for row in BOOK:
            doc=row["input"];text="".join(doc["chunks"]);pat=doc["needle"]
            starts=[i for i in range(len(text)) if text.startswith(pat,i)]
            self.assertEqual(run(doc)["starts"],starts)
            tail=run(doc)["tails"][-1]
            self.assertTrue(text.endswith(pat[:tail]))
            self.assertLess(tail,len(pat))


    def test_domain_view_via_user_cli(self):
        import subprocess,sys
        request={'needle': 'aba', 'chunks': ['ab', '', 'aba']}
        expected=[[], [], [0, 2]]
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("serial_matcher.py")),"--by-chunk"]
        result=subprocess.run(cmd,input=json.dumps(request),text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),expected)

    def test_domain_view_preserves_spool_batch_order(self):
        import subprocess,sys
        request={'needle': 'aba', 'chunks': ['ab', '', 'aba']}
        cmd=[sys.executable,"-B",str(Path(__file__).with_name("serial_matcher.py")),"--lines","--by-chunk"]
        payload=json.dumps(request)+"\n\n"+json.dumps(request)
        result=subprocess.run(cmd,input=payload,text=True,capture_output=True,timeout=8)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual([json.loads(line) for line in result.stdout.splitlines()],[[[], [], [0, 2]]]*2)
