"""Independent domain properties for spline_probe."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from spline_probe import spline_probe as run

BOOK = json.loads(Path(__file__).with_name("spline_probe_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_bezier_special_case(self):
        doc={"p":2,"knots":[0,0,0,2,2,2],"points":[0,4,0],"ticks":[0,1,2]}
        self.assertEqual(run(doc),[[0,1],[2,1],[0,1]])

    def test_ordinate_translation_is_exact(self):
        for case in BOOK[:5]:
            doc=copy.deepcopy(case["input"])
            original=list(map(lambda x:Fraction(*x),run(doc)))
            doc["points"]=[p-7 for p in doc["points"]]
            self.assertEqual([Fraction(*x) for x in run(doc)],[v-7 for v in original])
