package arearectangles

import (
	"testing"
)

func TestAdditionalInteriorHole(t *testing.T) {
	input := "q q q\nq . q\nq q q"
	got, err := AreaRectangles(input)
	if err == nil {
		t.Fatalf("interior hole: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalDisconnectedOnLastRow(t *testing.T) {
	input := "x . x"
	got, err := AreaRectangles(input)
	if err == nil {
		t.Fatalf("disconnected on last row: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalValidNames(t *testing.T) {
	input := "a-1 _B"
	got, err := AreaRectangles(input)
	if err != nil {
		t.Fatalf("valid names: valid input rejected: %v", err)
	}
	want := "_B:0,1:1x1;a-1:0,0:1x1"
	if got != want {
		t.Errorf("valid names mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
