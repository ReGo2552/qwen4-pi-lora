package muxlabelcopy

import (
	"testing"
)

func TestSpecTwoSegments(t *testing.T) {
	input := "/studio/red/a"
	got, err := MuxLabelCopy(input)
	if err != nil {
		t.Fatalf("two segments: valid input rejected: %v", err)
	}
	want := "red|a.proof|a"
	if got != want {
		t.Errorf("two segments mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEscapedSlash(t *testing.T) {
	input := "/studio/blue/front%2Fback"
	got, err := MuxLabelCopy(input)
	if err != nil {
		t.Fatalf("escaped slash: valid input rejected: %v", err)
	}
	want := "blue|front/back.proof|front/back"
	if got != want {
		t.Errorf("escaped slash mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnmatched(t *testing.T) {
	input := "/studio/red"
	got, err := MuxLabelCopy(input)
	if err == nil {
		t.Fatalf("unmatched: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
