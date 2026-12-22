"""Independent domain properties for territory_proof."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from territory_proof import territory_proof as run

BOOK = json.loads(Path(__file__).with_name("territory_proof_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_stone_chain_is_removed_before_territory(self):
        self.assertEqual(run({"rows":["XXX","XOO","XXX"],"dead":[[1,2]],"komi2":1}),
                         {"rows":["XXX","X..","XXX"],"area":{"X":9,"O":0},"neutral":0,"margin2":17})

    def test_mixed_and_borderless_empties_are_neutral(self):
        for board in (["X.O"],["..."],["O.X"]):
            result=run({"rows":board,"dead":[],"komi2":0})
            self.assertEqual(sum(result["area"].values())+result["neutral"],len(board[0]))
            self.assertEqual(result["neutral"],board[0].count("."))
