"""Public regression catalog for author aliases."""
import copy
import json
import unittest
from pathlib import Path

from author_aliases import author_aliases


ROOT = Path(__file__).parent
BOOK = json.loads((ROOT / "author_aliases_examples.json").read_text(encoding="utf-8"))


class AuthorAliasesCases(unittest.TestCase):
    def test_published_results(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                self.assertEqual(author_aliases(row["input"]), row["expected"])

    def test_object_stays_reusable(self):
        for row in BOOK[:4]:
            with self.subTest(label=row["label"]):
                saved = copy.deepcopy(row["input"])
                author_aliases(row["input"])
                self.assertEqual(row["input"], saved)

    def test_interleaved_evaluations(self):
        first, last = BOOK[0], BOOK[-1]
        one = author_aliases(copy.deepcopy(first["input"]))
        author_aliases(copy.deepcopy(last["input"]))
        two = author_aliases(copy.deepcopy(first["input"]))
        self.assertEqual(one, two)

    def test_output_is_roundtrippable_as_json(self):
        for row in BOOK:
            with self.subTest(label=row["label"]):
                value = author_aliases(row["input"])
                self.assertEqual(json.loads(json.dumps(value)), row["expected"])


if __name__ == "__main__":
    unittest.main()
