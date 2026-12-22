"""Public regression catalog for monotone blocks."""
import copy
import json
import unittest
from pathlib import Path

from monotone_blocks import monotone_blocks


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "monotone_blocks_examples.json").read_text(encoding="utf-8"))


class MonotoneBlocksCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(monotone_blocks(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                monotone_blocks(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = monotone_blocks(copy.deepcopy(first["input"]))
        monotone_blocks(copy.deepcopy(last["input"]))
        two = monotone_blocks(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = monotone_blocks(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
