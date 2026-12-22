"""Independent domain properties for domino_proofline."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from domino_proofline import domino_proofline as run

BOOK = json.loads(Path(__file__).with_name("domino_proofline_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_lexicographically_first_edge_can_be_a_dead_end(self):
        req={"start":"A","tiles":[["a","A","Z"],["b","A","B"],["c","B","A"]]}
        self.assertEqual(run(req),[["b","A","B"],["c","B","A"],["a","A","Z"]])

    def test_reverse_all_tiles_preserves_chain(self):
        for case in BOOK[:5]:
            doc=copy.deepcopy(case["input"])
            doc["tiles"]=[[k,b,a] for k,a,b in reversed(doc["tiles"])]
            self.assertEqual(run(doc),case["expected"])
