package bearoffturn

import (
	"testing"
)

func TestAdditionalOrderedSmallMove(t *testing.T) {
	input := "{\"Points\":[0,1,0,0,0,0],\"Dice\":[1,6]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("ordered small move: valid input rejected: %v", err)
	}
	want := "2:7"
	if got != want {
		t.Errorf("ordered small move mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDoubleOversized(t *testing.T) {
	input := "{\"Points\":[1,1,1,1,1,0],\"Dice\":[6,6]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("double oversized: valid input rejected: %v", err)
	}
	want := "4:24"
	if got != want {
		t.Errorf("double oversized mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNegative(t *testing.T) {
	input := "{\"Points\":[-1,0,0,0,0,0],\"Dice\":[1,6]}"
	got, err := BearoffTurn(input)
	if err == nil {
		t.Fatalf("negative: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}

func TestBoardRankingStableTieAndInvalid(t *testing.T) {
	inv := Inventory{Findings: []FileFinding{{Relative: "z", Kind: "ok", Output: "2:4"}, {Relative: "b", Kind: "ok", Output: "1:6"}, {Relative: "a", Kind: "ok", Output: "2:4"}, {Relative: "skip", Kind: "rejected"}}}
	p, e := inv.BestTurn()
	if e != nil || p != "a" {
		t.Fatalf("%q %v", p, e)
	}
	if _, e := (Inventory{}).BestTurn(); e == nil {
		t.Error("empty inventory returned a board")
	}
}
