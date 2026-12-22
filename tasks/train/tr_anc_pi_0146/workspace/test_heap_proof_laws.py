"""Independent domain properties for heap_proof."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from heap_proof import heap_proof as run

BOOK = json.loads(Path(__file__).with_name("heap_proof_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_conditional_keys_require_a_live_table(self):
        doc={"objects":{"R":["K"],"T":[],"K":[],"V":[]},"roots":["R"],"ephemerons":[["T","K","V"]],"weak":[["R","view","V"],["T","ghost","V"]]}
        self.assertEqual(run(doc),{"live":["K","R"],"cleared":[["R","view"]]})

    def test_a_reverse_dependency_chain_crosses_two_rounds(self):
        doc={"objects":{"R":["T","A"],"A":[],"T":[],"B":["C"],"C":[],"D":[],"E":[]},"roots":["R"],
             "ephemerons":[["T","C","D"],["T","A","B"],["E","D","E"]],"weak":[["T","unused","E"]]}
        self.assertEqual(run(doc),{"live":["A","B","C","D","R","T"],"cleared":[["T","unused"]]})
