package arearectangles

import (
	"testing"
)

func TestSpecMissingCorner(t *testing.T) {
	input := "x x\nx ."
	got, err := AreaRectangles(input)
	if err == nil {
		t.Fatalf("missing corner: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecMultipleAreas(t *testing.T) {
	input := "a a b\na a b\n. .. b"
	got, err := AreaRectangles(input)
	if err != nil {
		t.Fatalf("multiple areas: valid input rejected: %v", err)
	}
	want := "a:0,0:2x2;b:0,2:3x1"
	if got != want {
		t.Errorf("multiple areas mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnequalRows(t *testing.T) {
	input := "a b\nc"
	got, err := AreaRectangles(input)
	if err == nil {
		t.Fatalf("unequal rows: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecAllEmpty(t *testing.T) {
	input := ". ..\n... ."
	got, err := AreaRectangles(input)
	if err != nil {
		t.Fatalf("all empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("all empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
