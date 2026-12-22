package homerookledger

import (
	"testing"
)

func TestAdditionalBlackKingAndUnrelatedCapture(t *testing.T) {
	input := "KQkq\nk e8 a1 R"
	got, err := HomeRookLedger(input)
	if err != nil {
		t.Fatalf("black king and unrelated capture: valid input rejected: %v", err)
	}
	want := "K"
	if got != want {
		t.Errorf("black king and unrelated capture mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalCornerColor(t *testing.T) {
	input := "Qq\nR a8 b8 -"
	got, err := HomeRookLedger(input)
	if err != nil {
		t.Fatalf("corner color: valid input rejected: %v", err)
	}
	want := "Qq"
	if got != want {
		t.Errorf("corner color mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadPiece(t *testing.T) {
	input := "Q\nX a2 a3 -"
	got, err := HomeRookLedger(input)
	if err == nil {
		t.Fatalf("bad piece: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
