"""Independent domain properties for jump_notation."""
import unittest, copy, json, math
from pathlib import Path
from fractions import Fraction
from jump_notation import jump_notation as run

BOOK = json.loads(Path(__file__).with_name("jump_notation_examples.json").read_text(encoding="utf-8"))

class DomainProperties(unittest.TestCase):
    def test_shorter_branch_is_not_returned(self):
        req={"n":7,"piece":[2,2],"opponents":[[1,1],[3,3],[5,5]],"blocked":[]}
        self.assertEqual(run(req),[[[4,4],[6,6]]])

    def test_rotate_the_board_through_half_turn(self):
        for row in BOOK[:4]:
            doc=copy.deepcopy(row["input"]);edge=doc["n"]-1
            turn=lambda p:[edge-p[0],edge-p[1]]
            doc["piece"]=turn(doc["piece"])
            for key in ["opponents","blocked"]:doc[key]=list(map(turn,doc[key]))
            self.assertEqual(run(doc),sorted([[turn(p) for p in path] for path in row["expected"]]))
