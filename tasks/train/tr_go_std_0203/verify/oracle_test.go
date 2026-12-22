package spinepaths

import (
	"testing"
)

func TestAdditionalJoinThree(t *testing.T) {
	input := "A\tB\tC\n*v\t*v\t*v"
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("join three: valid input rejected: %v", err)
	}
	want := "A+B+C"
	if got != want {
		t.Errorf("join three mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalWidthChanged(t *testing.T) {
	input := "A\n*^\n."
	got, err := SpinePaths(input)
	if err == nil {
		t.Fatalf("width changed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalDuplicateTrack(t *testing.T) {
	input := "A\tA\n.\t."
	got, err := SpinePaths(input)
	if err == nil {
		t.Fatalf("duplicate track: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
