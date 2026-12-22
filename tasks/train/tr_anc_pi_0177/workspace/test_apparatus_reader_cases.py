"""Public regression catalog for apparatus reader."""
import copy
import json
import unittest
from pathlib import Path

from apparatus_reader import apparatus_reader


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "apparatus_reader_examples.json").read_text(encoding="utf-8"))


class ApparatusReaderCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(apparatus_reader(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                apparatus_reader(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = apparatus_reader(copy.deepcopy(first["input"]))
        apparatus_reader(copy.deepcopy(last["input"]))
        two = apparatus_reader(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = apparatus_reader(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
