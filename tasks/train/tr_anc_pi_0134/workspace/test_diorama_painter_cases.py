"""Public regression catalog for diorama painter."""
import copy
import json
import unittest
from pathlib import Path

from diorama_painter import diorama_painter


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "diorama_painter_examples.json").read_text(encoding="utf-8"))


class DioramaPainterCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(diorama_painter(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                diorama_painter(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = diorama_painter(copy.deepcopy(first["input"]))
        diorama_painter(copy.deepcopy(last["input"]))
        two = diorama_painter(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = diorama_painter(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
