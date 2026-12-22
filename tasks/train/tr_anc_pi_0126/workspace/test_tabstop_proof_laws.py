"""Independent domain properties for tabstop_proof."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from tabstop_proof import tabstop_proof as run

BOOK = json.loads(Path(__file__).with_name("tabstop_proof_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_escaped_dollar_and_forward_default(self):
        source=r"\$2 $\u0031 \u0024{1:paper} $0".replace(r"\u0031","1").replace(r"\u0024","$")
        result=run({"snippet":source})
        self.assertEqual(result["text"],"$2 paper paper ")
        self.assertEqual(result["stops"],[[1,[[3,8],[9,14]]]])
        self.assertEqual(result["caret"],15)

    def test_mirror_ranges_are_codepoint_indices(self):
        result=run({"snippet":"🌿$2:$2","values":{"2":"é"}})
        self.assertEqual(result,{"text":"🌿é:é","caret":4,"stops":[[2,[[1,2],[3,4]]]]})
