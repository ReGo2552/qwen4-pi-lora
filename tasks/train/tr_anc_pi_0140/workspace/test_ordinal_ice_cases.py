"""Public regression catalog for ordinal ice."""
import copy
import json
import unittest
from pathlib import Path

from ordinal_ice import ordinal_ice


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "ordinal_ice_examples.json").read_text(encoding="utf-8"))


class OrdinalIceCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(ordinal_ice(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                ordinal_ice(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = ordinal_ice(copy.deepcopy(first["input"]))
        ordinal_ice(copy.deepcopy(last["input"]))
        two = ordinal_ice(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = ordinal_ice(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
