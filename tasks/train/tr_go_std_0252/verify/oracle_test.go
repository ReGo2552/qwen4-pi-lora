package hatchords

import (
	"testing"
)

func TestAdditionalSubsetNeeded(t *testing.T) {
	input := "{\"Bindings\":[\"diag=h0.6\",\"one=h0.2\"],\"Frames\":[[2],[7]]}"
	got, err := HatChords(input)
	if err != nil {
		t.Fatalf("subset needed: valid input rejected: %v", err)
	}
	want := "one\ndiag+one"
	if got != want {
		t.Errorf("subset needed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalCenter(t *testing.T) {
	input := "{\"Bindings\":[\"v=h0.1\"],\"Frames\":[[]]}"
	got, err := HatChords(input)
	if err != nil {
		t.Fatalf("center: valid input rejected: %v", err)
	}
	want := "-"
	if got != want {
		t.Errorf("center mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnboundMask(t *testing.T) {
	input := "{\"Bindings\":[\"bad=h0.0\"],\"Frames\":[]}"
	got, err := HatChords(input)
	if err == nil {
		t.Fatalf("unbound mask: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
