package homerookledger

import (
	"testing"
)

func TestSpecCapitalFile(t *testing.T) {
	input := "QK\nR A1 A3 -"
	got, err := HomeRookLedger(input)
	if err != nil {
		t.Fatalf("capital file: valid input rejected: %v", err)
	}
	want := "K"
	if got != want {
		t.Errorf("capital file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOpposingRookCaptured(t *testing.T) {
	input := "KQkq\nR a1 a8 r"
	got, err := HomeRookLedger(input)
	if err != nil {
		t.Fatalf("opposing rook captured: valid input rejected: %v", err)
	}
	want := "Kk"
	if got != want {
		t.Errorf("opposing rook captured mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMovingAKing(t *testing.T) {
	input := "KQkq\nk e8 d7 -"
	got, err := HomeRookLedger(input)
	if err != nil {
		t.Fatalf("moving a king: valid input rejected: %v", err)
	}
	want := "KQ"
	if got != want {
		t.Errorf("moving a king mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNotRestored(t *testing.T) {
	input := "K\nR h1 h5 -\nR h5 h1 -"
	got, err := HomeRookLedger(input)
	if err != nil {
		t.Fatalf("not restored: valid input rejected: %v", err)
	}
	want := "- -"
	if got != want {
		t.Errorf("not restored mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMalformedSquare(t *testing.T) {
	input := "K\nR a0 h8 -"
	got, err := HomeRookLedger(input)
	if err == nil {
		t.Fatalf("malformed square: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecDuplicateRight(t *testing.T) {
	input := "KK"
	got, err := HomeRookLedger(input)
	if err == nil {
		t.Fatalf("duplicate right: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
