"""Independent domain properties for pattern_proof."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from pattern_proof import pattern_proof as run

BOOK = json.loads(Path(__file__).with_name("pattern_proof_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_weights_compete_before_parity(self):
        doc={"word":"abab","patterns":["a1b","a2b"],"left":0,"right":0}
        self.assertEqual(run(doc),{"cuts":[],"parts":["abab"]})
        doc["patterns"].extend(["a3b","a1b"])
        self.assertEqual(run(doc)["cuts"],[1,3])

    def test_minima_and_case_do_not_change_source(self):
        doc={"word":"AbAb","patterns":["a3b"],"left":2,"right":1}
        self.assertEqual(run(doc),{"cuts":[3],"parts":["AbA","b"]})
        doc["left"]=4
        self.assertEqual(run(doc)["parts"],["AbAb"])
