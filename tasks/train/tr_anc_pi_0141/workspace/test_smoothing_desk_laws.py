"""Independent domain properties for smoothing_desk."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from smoothing_desk import smoothing_desk as run

BOOK = json.loads(Path(__file__).with_name("smoothing_desk_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_irregular_grid_reproduces_quadratic_and_derivative(self):
        xs=[-4,-1,0,3,7]
        doc={"data":[[t,2*t*t-3*t+5] for t in xs[::-1]],"queries":[-1,0,3],"radius":2,"degree":2}
        self.assertEqual(run(doc),[[[2*t*t-3*t+5,1],[4*t-3,1]] for t in doc["queries"]])

    def test_a_single_sample_has_zero_slope(self):
        d={"data":[[6,-7]],"queries":[6],"radius":3,"degree":2}
        self.assertEqual(run(d),[[[-7,1],[0,1]]])
