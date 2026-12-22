package holecursor

import (
	"testing"
)

func TestSpecPunchLength(t *testing.T) {
	input := "{\"Size\":8,\"Ops\":[\"W 0 8\",\"P 3 2\",\"H 0\",\"D 3\"]}"
	got, err := HoleCursor(input)
	if err != nil {
		t.Fatalf("punch length: valid input rejected: %v", err)
	}
	want := "3,5"
	if got != want {
		t.Errorf("punch length mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecVirtualHole(t *testing.T) {
	input := "{\"Size\":4,\"Ops\":[\"W 1 4\",\"H 1\",\"D 4\",\"H 4\"]}"
	got, err := HoleCursor(input)
	if err != nil {
		t.Fatalf("virtual hole: valid input rejected: %v", err)
	}
	want := "4,-,-"
	if got != want {
		t.Errorf("virtual hole mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyAndGap(t *testing.T) {
	input := "{\"Size\":5,\"Ops\":[\"D 0\",\"H 0\",\"W 3 1\",\"D 1\"]}"
	got, err := HoleCursor(input)
	if err != nil {
		t.Fatalf("empty and gap: valid input rejected: %v", err)
	}
	want := "-,0,3"
	if got != want {
		t.Errorf("empty and gap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecZeroFile(t *testing.T) {
	input := "{\"Size\":0,\"Ops\":[\"H 0\",\"D 0\"]}"
	got, err := HoleCursor(input)
	if err != nil {
		t.Fatalf("zero file: valid input rejected: %v", err)
	}
	want := "-,-"
	if got != want {
		t.Errorf("zero file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNegativeExtent(t *testing.T) {
	input := "{\"Size\":4,\"Ops\":[\"P 0 -2\"]}"
	got, err := HoleCursor(input)
	if err == nil {
		t.Fatalf("negative extent: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecWrongArity(t *testing.T) {
	input := "{\"Size\":4,\"Ops\":[\"W 0\"]}"
	got, err := HoleCursor(input)
	if err == nil {
		t.Fatalf("wrong arity: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
