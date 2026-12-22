"""Independent domain properties for relief_peaks."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from relief_peaks import relief_peaks as run

BOOK = json.loads(Path(__file__).with_name("relief_peaks_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_saddle_and_equal_height_are_separate_concepts(self):
        doc={"height":[[5,2,4,1,5]],"floor":0}
        self.assertEqual(run(doc),[[0,0,5,0,5],[0,2,4,2,2],[0,4,5,0,5]])

    def test_adding_a_constant_preserves_prominence(self):
        for row in BOOK[:3]:
            doc=copy.deepcopy(row["input"])
            doc["height"]=[[v+7 for v in band] for band in doc["height"]];doc["floor"]+=7
            original=row["expected"]
            self.assertEqual(run(doc),[[y,x,h+7,k+7,p] for y,x,h,k,p in original])
