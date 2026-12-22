"""Public regression catalog for dance progression."""
import copy
import json
import unittest
from pathlib import Path

from dance_progression import dance_progression


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "dance_progression_examples.json").read_text(encoding="utf-8"))


class DanceProgressionCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(dance_progression(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                dance_progression(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = dance_progression(copy.deepcopy(first["input"]))
        dance_progression(copy.deepcopy(last["input"]))
        two = dance_progression(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = dance_progression(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
