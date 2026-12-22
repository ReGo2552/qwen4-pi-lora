package outersections

import (
	"testing"
)

func TestSpecNested(t *testing.T) {
	input := "abcdefgh\n2 5 1 3"
	got, err := OuterSections(input)
	if err != nil {
		t.Fatalf("nested: valid input rejected: %v", err)
	}
	want := "3:646566"
	if got != want {
		t.Errorf("nested mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyAtEnd(t *testing.T) {
	input := "abcde\n1 3 3 0"
	got, err := OuterSections(input)
	if err != nil {
		t.Fatalf("empty at end: valid input rejected: %v", err)
	}
	want := "4:"
	if got != want {
		t.Errorf("empty at end mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOverflow(t *testing.T) {
	input := "abc\n0 4 0 1"
	got, err := OuterSections(input)
	if err == nil {
		t.Fatalf("overflow: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
