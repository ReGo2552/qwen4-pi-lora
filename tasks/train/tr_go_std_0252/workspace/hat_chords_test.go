package hatchords

import (
	"testing"
)

func TestSpecDiagonal(t *testing.T) {
	input := "{\"Bindings\":[\"up=h0.1\",\"right=h0.2\",\"diag=h0.3\"],\"Frames\":[[3],[1],[0]]}"
	got, err := HatChords(input)
	if err != nil {
		t.Fatalf("diagonal: valid input rejected: %v", err)
	}
	want := "up+right+diag\nup\n-"
	if got != want {
		t.Errorf("diagonal mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecWrongHat(t *testing.T) {
	input := "{\"Bindings\":[\"x=h1.4\"],\"Frames\":[[4],[0,4]]}"
	got, err := HatChords(input)
	if err != nil {
		t.Fatalf("wrong hat: valid input rejected: %v", err)
	}
	want := "-\nx"
	if got != want {
		t.Errorf("wrong hat mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadBit(t *testing.T) {
	input := "{\"Bindings\":[\"u=h0.1\"],\"Frames\":[[17]]}"
	got, err := HatChords(input)
	if err == nil {
		t.Fatalf("bad bit: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecDuplicate(t *testing.T) {
	input := "{\"Bindings\":[\"u=h0.2\",\"u=h1.2\"],\"Frames\":[]}"
	got, err := HatChords(input)
	if err == nil {
		t.Fatalf("duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
