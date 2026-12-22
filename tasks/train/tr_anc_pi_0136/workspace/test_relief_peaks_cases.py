"""Public regression catalog for relief peaks."""
import copy
import json
import unittest
from pathlib import Path

from relief_peaks import relief_peaks


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "relief_peaks_examples.json").read_text(encoding="utf-8"))


class ReliefPeaksCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(relief_peaks(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                relief_peaks(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = relief_peaks(copy.deepcopy(first["input"]))
        relief_peaks(copy.deepcopy(last["input"]))
        two = relief_peaks(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = relief_peaks(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
