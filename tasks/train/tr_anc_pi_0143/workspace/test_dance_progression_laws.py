"""Independent domain properties for dance_progression."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from dance_progression import dance_progression as run

BOOK = json.loads(Path(__file__).with_name("dance_progression_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_reverse_wheel_and_double_trade_restore_formation(self):
        rows=[["A","a"],["B","b"],["C","c"]]
        result=run({"lines":rows,"calls":["wheel","return","trade","trade"],"lead":"A"})
        self.assertEqual(result["rows"],rows)
        self.assertEqual(result["route"],[[0,0],[2,0],[0,0],[2,0],[0,0]])

    def test_a_pause_in_passes_does_not_consume_parity(self):
        rows=[["A","a"],["B","b"],["C","c"]]
        result=run({"lines":rows,"calls":["pass","swap","swap","pass"],"lead":"A"})
        self.assertEqual(result["rows"],[rows[1],rows[2],rows[0]])
