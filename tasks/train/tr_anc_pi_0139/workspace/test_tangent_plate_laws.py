"""Independent domain properties for tangent_plate."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from tangent_plate import tangent_plate as run

BOOK = json.loads(Path(__file__).with_name("tangent_plate_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_cardinal_chart_points(self):
        doc={"center":[0,0],"samples":[[0,0],[45,0],[0,45],[90,0],[180,0]],"turn":0}
        self.assertEqual(run(doc),[[0,0],[1,0],[0,1],None,None])

    def test_quarter_turn_rotates_visible_plane(self):
        doc={"center":[179,20],"samples":[[-179,21],[172,18],[0,0]],"turn":0}
        initial=run(doc);doc["turn"]=90
        expected=[None if p is None else [-p[1],p[0]] for p in initial]
        self.assertEqual(run(doc),expected)
