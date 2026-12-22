"""Public regression catalog for bisect desk."""
import copy
import json
import unittest
from pathlib import Path

from bisect_desk import bisect_desk


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "bisect_desk_examples.json").read_text(encoding="utf-8"))


class BisectDeskCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(bisect_desk(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                bisect_desk(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = bisect_desk(copy.deepcopy(first["input"]))
        bisect_desk(copy.deepcopy(last["input"]))
        two = bisect_desk(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = bisect_desk(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
