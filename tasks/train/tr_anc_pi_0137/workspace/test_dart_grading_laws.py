"""Independent domain properties for dart_grading."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from dart_grading import dart_grading as run

BOOK = json.loads(Path(__file__).with_name("dart_grading_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_touching_darts_form_one_preimage(self):
        req={"darts":[[4,7],[2,4]],"points":[1,2,3,7,8],"queries":[1,2,3]}
        self.assertEqual(run(req),{"finished":[1,2,2,2,3],"source":[[1,1],[2,7],[8,8]]})

    def test_inverse_endpoints_fold_back(self):
        for row in BOOK[:4]:
            doc=copy.deepcopy(row["input"]);q=doc["queries"]
            got=run(doc);doc["points"]=[v for limits in got["source"] for v in limits]
            self.assertEqual(run(doc)["finished"],[k for k in q for _ in range(2)])
