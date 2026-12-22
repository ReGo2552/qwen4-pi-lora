"""Public regression catalog for quadratic contours."""
import copy
import json
import unittest
from pathlib import Path

from quadratic_contours import quadratic_contours


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "quadratic_contours_examples.json").read_text(encoding="utf-8"))


class QuadraticContoursCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(quadratic_contours(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                quadratic_contours(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = quadratic_contours(copy.deepcopy(first["input"]))
        quadratic_contours(copy.deepcopy(last["input"]))
        two = quadratic_contours(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = quadratic_contours(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
