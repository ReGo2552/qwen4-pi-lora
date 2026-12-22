package tapemarks

import (
	"testing"
)

func TestSpecEmptyFile(t *testing.T) {
	input := "A | | B\nFSF 1\nREAD\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("empty file: valid input rejected: %v", err)
	}
	want := "EOF B"
	if got != want {
		t.Errorf("empty file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSkipOneFile(t *testing.T) {
	input := "a b | c\nFSF 1\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("skip one file: valid input rejected: %v", err)
	}
	want := "c"
	if got != want {
		t.Errorf("skip one file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRewindAcrossMark(t *testing.T) {
	input := "a | b\nREAD\nREAD\nBSR 1\nREAD\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("rewind across mark: valid input rejected: %v", err)
	}
	want := "a EOF EOF b"
	if got != want {
		t.Errorf("rewind across mark mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEndStays(t *testing.T) {
	input := "a\nFSF 9\nREAD\nREAD\nREW\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("end stays: valid input rejected: %v", err)
	}
	want := "EOT EOT a"
	if got != want {
		t.Errorf("end stays mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBlankTape(t *testing.T) {
	input := "\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("blank tape: valid input rejected: %v", err)
	}
	want := "EOT"
	if got != want {
		t.Errorf("blank tape mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNegativeCount(t *testing.T) {
	input := "a\nBSR -1"
	got, err := TapeMarks(input)
	if err == nil {
		t.Fatalf("negative count: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBackspaceTwoRecordsIncludingAMark(t *testing.T) {
	input := "a | b | c\nFSF 2\nBSR 2\nREAD\nREAD\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("backspace two records including a mark: valid input rejected: %v", err)
	}
	want := "b EOF c"
	if got != want {
		t.Errorf("backspace two records including a mark mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFileSkipIncludesEmptyFile(t *testing.T) {
	input := "| | | q\nFSF 2\nREAD\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("file skip includes empty file: valid input rejected: %v", err)
	}
	want := "EOF q"
	if got != want {
		t.Errorf("file skip includes empty file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBackspaceAtOriginSaturates(t *testing.T) {
	input := "one\nBSR 99\nREAD\nREAD\nBSR 1\nREAD"
	got, err := TapeMarks(input)
	if err != nil {
		t.Fatalf("backspace at origin saturates: valid input rejected: %v", err)
	}
	want := "one EOT one"
	if got != want {
		t.Errorf("backspace at origin saturates mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadOperandOnRead(t *testing.T) {
	input := "| a\nREAD 4"
	got, err := TapeMarks(input)
	if err == nil {
		t.Fatalf("bad operand on read: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
