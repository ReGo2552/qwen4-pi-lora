"""Public regression catalog for trailer tail."""
import copy
import json
import unittest
from pathlib import Path

from trailer_tail import trailer_tail


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "trailer_tail_examples.json").read_text(encoding="utf-8"))


class TrailerTailCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(trailer_tail(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                trailer_tail(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = trailer_tail(copy.deepcopy(first["input"]))
        trailer_tail(copy.deepcopy(last["input"]))
        two = trailer_tail(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = trailer_tail(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
