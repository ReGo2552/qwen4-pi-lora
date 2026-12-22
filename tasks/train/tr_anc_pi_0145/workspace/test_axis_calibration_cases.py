"""Public regression catalog for axis calibration."""
import copy
import json
import unittest
from pathlib import Path

from axis_calibration import axis_calibration


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "axis_calibration_examples.json").read_text(encoding="utf-8"))


class AxisCalibrationCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(axis_calibration(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                axis_calibration(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = axis_calibration(copy.deepcopy(first["input"]))
        axis_calibration(copy.deepcopy(last["input"]))
        two = axis_calibration(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = axis_calibration(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
