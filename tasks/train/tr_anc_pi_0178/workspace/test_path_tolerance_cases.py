"""Public regression catalog for path tolerance."""
import copy
import json
import unittest
from pathlib import Path

from path_tolerance import path_tolerance


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "path_tolerance_examples.json").read_text(encoding="utf-8"))


class PathToleranceCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(path_tolerance(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                path_tolerance(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = path_tolerance(copy.deepcopy(first["input"]))
        path_tolerance(copy.deepcopy(last["input"]))
        two = path_tolerance(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = path_tolerance(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
