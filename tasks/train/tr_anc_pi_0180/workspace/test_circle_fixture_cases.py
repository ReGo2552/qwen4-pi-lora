"""Public regression catalog for circle fixture."""
import copy
import json
import unittest
from pathlib import Path

from circle_fixture import circle_fixture


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "circle_fixture_examples.json").read_text(encoding="utf-8"))


class CircleFixtureCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(circle_fixture(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                circle_fixture(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = circle_fixture(copy.deepcopy(first["input"]))
        circle_fixture(copy.deepcopy(last["input"]))
        two = circle_fixture(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = circle_fixture(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
