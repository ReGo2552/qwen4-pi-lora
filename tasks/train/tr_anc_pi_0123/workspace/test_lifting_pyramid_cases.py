"""Public regression catalog for lifting pyramid."""
import copy
import json
import unittest
from pathlib import Path

from lifting_pyramid import lifting_pyramid


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "lifting_pyramid_examples.json").read_text(encoding="utf-8"))


class LiftingPyramidCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(lifting_pyramid(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                lifting_pyramid(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = lifting_pyramid(copy.deepcopy(first["input"]))
        lifting_pyramid(copy.deepcopy(last["input"]))
        two = lifting_pyramid(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = lifting_pyramid(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
