"""Independent domain properties for ephemeris_strip."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from ephemeris_strip import ephemeris_strip as run

BOOK = json.loads(Path(__file__).with_name("ephemeris_strip_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_constant_velocity_gives_a_straight_line(self):
        doc={"knots":[[4,9,2],[0,1,2]],"t":[-5,0,1,2,3,4,10]}
        self.assertEqual(run(doc),[[n,1] for n in [1,1,3,5,7,9,9]])

    def test_repeated_epoch_uses_latest_value(self):
        doc={"knots":[[2,17,0],[6,9,0],[2,1,0]],"t":[2,4,6]}
        self.assertEqual(run(doc),[[1,1],[5,1],[9,1]])
