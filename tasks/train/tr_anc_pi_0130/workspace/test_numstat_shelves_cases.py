"""Public regression catalog for numstat shelves."""
import copy
import json
import unittest
from pathlib import Path

from numstat_shelves import numstat_shelves


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "numstat_shelves_examples.json").read_text(encoding="utf-8"))


class NumstatShelvesCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(numstat_shelves(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                numstat_shelves(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = numstat_shelves(copy.deepcopy(first["input"]))
        numstat_shelves(copy.deepcopy(last["input"]))
        two = numstat_shelves(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = numstat_shelves(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
