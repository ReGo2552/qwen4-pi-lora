package bearoffturn

import (
	"testing"
)

func TestSpecFourDoubles(t *testing.T) {
	input := "{\"Points\":[4,0,0,0,0,0],\"Dice\":[1,1]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("four doubles: valid input rejected: %v", err)
	}
	want := "4:4"
	if got != want {
		t.Errorf("four doubles mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOneDieHighest(t *testing.T) {
	input := "{\"Points\":[1,0,0,0,0,0],\"Dice\":[2,5]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("one die highest: valid input rejected: %v", err)
	}
	want := "1:5"
	if got != want {
		t.Errorf("one die highest mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMoveThenOff(t *testing.T) {
	input := "{\"Points\":[0,0,0,1,0,0],\"Dice\":[2,2]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("move then off: valid input rejected: %v", err)
	}
	want := "2:4"
	if got != want {
		t.Errorf("move then off mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoPieces(t *testing.T) {
	input := "{\"Points\":[0,0,0,0,0,0],\"Dice\":[2,6]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("no pieces: valid input rejected: %v", err)
	}
	want := "0:0"
	if got != want {
		t.Errorf("no pieces mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadRoll(t *testing.T) {
	input := "{\"Points\":[1,1,1,1,1,1],\"Dice\":[0,3]}"
	got, err := BearoffTurn(input)
	if err == nil {
		t.Fatalf("bad roll: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecTooMany(t *testing.T) {
	input := "{\"Points\":[6,6,6,6,6,6],\"Dice\":[1,2]}"
	got, err := BearoffTurn(input)
	if err == nil {
		t.Fatalf("too many: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecMiddlePairCanPlayBothAsMovement(t *testing.T) {
	input := "{\"Points\":[0,0,0,0,0,1],\"Dice\":[2,3]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("middle pair can play both as movement: valid input rejected: %v", err)
	}
	want := "2:5"
	if got != want {
		t.Errorf("middle pair can play both as movement mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOversizedDieCanRemoveHighestOfSeveral(t *testing.T) {
	input := "{\"Points\":[1,0,0,1,0,0],\"Dice\":[6,4]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("oversized die can remove highest of several: valid input rejected: %v", err)
	}
	want := "2:10"
	if got != want {
		t.Errorf("oversized die can remove highest of several mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFourMovesOnLongPoint(t *testing.T) {
	input := "{\"Points\":[0,0,0,0,1,0],\"Dice\":[1,1]}"
	got, err := BearoffTurn(input)
	if err != nil {
		t.Fatalf("four moves on long point: valid input rejected: %v", err)
	}
	want := "4:4"
	if got != want {
		t.Errorf("four moves on long point mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
