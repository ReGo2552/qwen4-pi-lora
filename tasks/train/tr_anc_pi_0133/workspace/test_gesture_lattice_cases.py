"""Public regression catalog for gesture lattice."""
import copy
import json
import unittest
from pathlib import Path

from gesture_lattice import gesture_lattice


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "gesture_lattice_examples.json").read_text(encoding="utf-8"))


class GestureLatticeCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(gesture_lattice(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                gesture_lattice(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = gesture_lattice(copy.deepcopy(first["input"]))
        gesture_lattice(copy.deepcopy(last["input"]))
        two = gesture_lattice(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = gesture_lattice(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
