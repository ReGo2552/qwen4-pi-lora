"""Public regression catalog for broken rhythm."""
import copy
import json
import unittest
from pathlib import Path

from broken_rhythm import broken_rhythm


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "broken_rhythm_examples.json").read_text(encoding="utf-8"))


class BrokenRhythmCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(broken_rhythm(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                broken_rhythm(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = broken_rhythm(copy.deepcopy(first["input"]))
        broken_rhythm(copy.deepcopy(last["input"]))
        two = broken_rhythm(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = broken_rhythm(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
