"""Public regression catalog for tabstop proof."""
import copy
import json
import unittest
from pathlib import Path

from tabstop_proof import tabstop_proof


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "tabstop_proof_examples.json").read_text(encoding="utf-8"))


class TabstopProofCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(tabstop_proof(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                tabstop_proof(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = tabstop_proof(copy.deepcopy(first["input"]))
        tabstop_proof(copy.deepcopy(last["input"]))
        two = tabstop_proof(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = tabstop_proof(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
