"""Independent domain properties for binder_steps."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from binder_steps import binder_steps as run

BOOK = json.loads(Path(__file__).with_name("binder_steps_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_substitution_avoids_capturing_an_outer_variable(self):
        red=["a",["l",["l",["v",1]]],["v",0]]
        value=run({"term":red,"limit":1})
        self.assertEqual(value,{"trace":[red,["l",["v",1]]],"complete":True})

    def test_unused_argument_is_not_reduced_first(self):
        arg=["a",["l",["v",0]],["f","later"]]
        expr=["a",["l",["f","immediate"]],arg]
        self.assertEqual(run({"term":expr,"limit":1})["trace"],[expr,["f","immediate"]])
        self.assertFalse(run({"term":expr,"limit":0})["complete"])
