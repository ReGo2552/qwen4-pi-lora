"""Public regression catalog for dispatch linearizer."""
import copy
import json
import unittest
from pathlib import Path

from dispatch_linearizer import dispatch_linearizer


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "dispatch_linearizer_examples.json").read_text(encoding="utf-8"))


class DispatchLinearizerCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(dispatch_linearizer(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                dispatch_linearizer(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = dispatch_linearizer(copy.deepcopy(first["input"]))
        dispatch_linearizer(copy.deepcopy(last["input"]))
        two = dispatch_linearizer(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = dispatch_linearizer(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
