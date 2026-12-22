package tapemarks

import (
	"testing"
)

func TestAdditionalIdenticalData(t *testing.T) {
	input := "x x | z\nREAD\nREAD\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("identical data: valid input rejected: %v", err)
	}
	want := "x x EOF"
	if got != want {
		t.Errorf("identical data mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalZeroFsf(t *testing.T) {
	input := "| x\nFSF 0\nREAD\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("zero fsf: valid input rejected: %v", err)
	}
	want := "EOF x"
	if got != want {
		t.Errorf("zero fsf mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadOp(t *testing.T) {
	input := "abc\nWR 0"
	got, err := TapeMarks(input)
	if err == nil {
		t.Fatalf("bad op: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
