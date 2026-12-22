"""Public regression catalog for ephemeris strip."""
import copy
import json
import unittest
from pathlib import Path

from ephemeris_strip import ephemeris_strip


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "ephemeris_strip_examples.json").read_text(encoding="utf-8"))


class EphemerisStripCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(ephemeris_strip(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                ephemeris_strip(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = ephemeris_strip(copy.deepcopy(first["input"]))
        ephemeris_strip(copy.deepcopy(last["input"]))
        two = ephemeris_strip(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = ephemeris_strip(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
