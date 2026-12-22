"""Public regression catalog for warning capture."""
import copy
import json
import unittest
from pathlib import Path

from warning_capture import warning_capture


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "warning_capture_examples.json").read_text(encoding="utf-8"))


class WarningCaptureCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(warning_capture(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                warning_capture(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = warning_capture(copy.deepcopy(first["input"]))
        warning_capture(copy.deepcopy(last["input"]))
        two = warning_capture(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = warning_capture(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
