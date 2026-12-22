package tenthframe

import (
	"testing"
)

func TestSpecPerfect(t *testing.T) {
	input := "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X"
	got, err := TenthFrame(input)
	if err != nil {
		t.Fatalf("perfect: valid input rejected: %v", err)
	}
	want := "30 60 90 120 150 180 210 240 270 300"
	if got != want {
		t.Errorf("perfect mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBonusAcrossFrames(t *testing.T) {
	input := "10\n2 5\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n"
	got, err := TenthFrame(input)
	if err != nil {
		t.Fatalf("bonus across frames: valid input rejected: %v", err)
	}
	want := "17 24 24 24 24 24 24 24 24 24"
	if got != want {
		t.Errorf("bonus across frames mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSpareFinal(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n4 6 9"
	got, err := TenthFrame(input)
	if err != nil {
		t.Fatalf("spare final: valid input rejected: %v", err)
	}
	want := "0 0 0 0 0 0 0 0 0 19"
	if got != want {
		t.Errorf("spare final mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrdinaryAll(t *testing.T) {
	input := "1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n"
	got, err := TenthFrame(input)
	if err != nil {
		t.Fatalf("ordinary all: valid input rejected: %v", err)
	}
	want := "2 4 6 8 10 12 14 16 18 20"
	if got != want {
		t.Errorf("ordinary all mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFinalRack(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\nX 3 8"
	got, err := TenthFrame(input)
	if err == nil {
		t.Fatalf("final rack: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecIncomplete(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n"
	got, err := TenthFrame(input)
	if err == nil {
		t.Fatalf("incomplete: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
