"""Public regression catalog for epub text slots."""
import copy
import json
import unittest
from pathlib import Path

from epub_text_slots import epub_text_slots


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "epub_text_slots_examples.json").read_text(encoding="utf-8"))


class EpubTextSlotsCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(epub_text_slots(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                epub_text_slots(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = epub_text_slots(copy.deepcopy(first["input"]))
        epub_text_slots(copy.deepcopy(last["input"]))
        two = epub_text_slots(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = epub_text_slots(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
