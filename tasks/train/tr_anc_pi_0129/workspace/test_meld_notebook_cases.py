"""Public regression catalog for meld notebook."""
import copy
import json
import unittest
from pathlib import Path

from meld_notebook import meld_notebook


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "meld_notebook_examples.json").read_text(encoding="utf-8"))


class MeldNotebookCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(meld_notebook(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                meld_notebook(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = meld_notebook(copy.deepcopy(first["input"]))
        meld_notebook(copy.deepcopy(last["input"]))
        two = meld_notebook(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = meld_notebook(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
