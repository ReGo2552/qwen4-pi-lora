"""Independent domain properties for chart_recognizer."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from chart_recognizer import chart_recognizer as run

BOOK = json.loads(Path(__file__).with_name("chart_recognizer_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_nullable_left_recursion_and_absent_terminal(self):
        grammar={"S":[["A","b"]],"A":[[],["A","a"]]}
        got=run({"rules":grammar,"start":"S","words":["b","aaaabb","ab","aa",""]})
        self.assertEqual(got,[[1],[5],[2],[],[]])

    def test_prefixes_include_zero_only_when_derivable(self):
        req={"rules":{"S":[[],["a","S"]]},"start":"S","words":["","aaab","ba","a"]}
        self.assertEqual(run(req),[[0],[0,1,2,3],[0],[0,1]])
