package outersections

import (
	"testing"
)

func TestAdditionalBytesNotRunes(t *testing.T) {
	input := "éxyz\n2 3 1 1"
	got, err := OuterSections(input)
	if err != nil {
		t.Fatalf("bytes not runes: valid input rejected: %v", err)
	}
	want := "3:79"
	if got != want {
		t.Errorf("bytes not runes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalWhole(t *testing.T) {
	input := "abc\n0 3 0 3"
	got, err := OuterSections(input)
	if err != nil {
		t.Fatalf("whole: valid input rejected: %v", err)
	}
	want := "0:616263"
	if got != want {
		t.Errorf("whole mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNegative(t *testing.T) {
	input := "abc\n0 2 -1 1"
	got, err := OuterSections(input)
	if err == nil {
		t.Fatalf("negative: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
