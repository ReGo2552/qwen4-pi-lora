"""Independent domain properties for meld_notebook."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from meld_notebook import meld_notebook as run

BOOK = json.loads(Path(__file__).with_name("meld_notebook_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_seven_through_nine_can_form_a_run(self):
        hand=["a1"]*2+["a7","a8","a9"]+["b1"]*3+["b5"]*3+["c6"]*3
        self.assertEqual(run({"tiles":hand}),["a1"])

    def test_multiset_not_input_order_and_exact_size(self):
        for case in BOOK[:4]:
            tiles=case["input"]["tiles"]
            self.assertEqual(run({"tiles":tiles[::-1]}),case["expected"])
            self.assertEqual(run({"tiles":tiles[:-1]}),[])
