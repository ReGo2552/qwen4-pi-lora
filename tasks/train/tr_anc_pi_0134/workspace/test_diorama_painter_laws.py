"""Independent domain properties for diorama_painter."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from diorama_painter import diorama_painter as run

BOOK = json.loads(Path(__file__).with_name("diorama_painter_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_split_tie_and_hidden_leaf(self):
        doc={"nodes":{"top":["y",1,"lo","hi"],"lo":["x",-2,"A","B"]},"root":"top","hidden":[],"eye":[-3,1]}
        self.assertEqual(run(doc),{"order":["B","A","hi"],"joins":[["B","A"],["A","hi"]]})
        doc["hidden"]=["A"]
        self.assertEqual(run(doc),{"order":["B","hi"],"joins":[["B","hi"]]})

    def test_filtering_stays_a_subsequence(self):
        for row in BOOK[:4]:
            doc=copy.deepcopy(row["input"]);all_leaves=set(doc["hidden"]);doc["hidden"]=[]
            whole=run(doc)["order"]
            self.assertEqual([item for item in whole if item not in all_leaves],row["expected"]["order"])
