"""Independent domain properties for clade_ruler."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from clade_ruler import clade_ruler as run

BOOK = json.loads(Path(__file__).with_name("clade_ruler_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_shared_parent_has_no_distance_cost(self):
        doc={"tree":"((A:2,B:3):7,C:5);","pairs":[["A","B"],["A","C"],["C","A"],["B","B"]]}
        self.assertEqual(run(doc),[5,14,14,0])

    def test_leaf_order_does_not_change_distance(self):
        data={"pairs":[["A","C"],["B","C"],["A","B"]],"tree":"(C:3,(B,A:4):6);"}
        original=run(data);data["tree"]="((A:4,B):6,C:3);"
        self.assertEqual(run(data),original)
