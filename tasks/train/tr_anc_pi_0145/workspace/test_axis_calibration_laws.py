"""Independent domain properties for axis_calibration."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from axis_calibration import axis_calibration as run

BOOK = json.loads(Path(__file__).with_name("axis_calibration_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_asymmetric_design_range_and_segment(self):
        req={"range":[-10,0,20],"map":[[-1,-1],[0,0],[0.5,0.75],[1,1]],
             "positions":[-99,-5,0,5,10,15,99]}
        self.assertEqual(run(req),[[-1,1],[-1,2],[0,1],[3,8],[3,4],[7,8],[1,1]])

    def test_translation_of_design_space_does_not_move_a_glyph(self):
        for row in BOOK[:3]:
            doc=copy.deepcopy(row["input"])
            doc["range"]=[k+11 for k in doc["range"]]
            doc["positions"]=[k+11 for k in doc["positions"]]
            self.assertEqual(run(doc),row["expected"])
