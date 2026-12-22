package tabstoppanel

import (
	"testing"
)

func TestSpecStrictSuccessor(t *testing.T) {
	input := "20\nAT 8\nHT\nCBT"
	got, err := TabStopPanel(input)
	if err != nil {
		t.Fatalf("strict successor: valid input rejected: %v", err)
	}
	want := "16,8"
	if got != want {
		t.Errorf("strict successor mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSparseCustom(t *testing.T) {
	input := "12\nCLEARALL\nAT 2\nSET\nAT 0\nHT\nHT\nCBT"
	got, err := TabStopPanel(input)
	if err != nil {
		t.Fatalf("sparse custom: valid input rejected: %v", err)
	}
	want := "2,11,2"
	if got != want {
		t.Errorf("sparse custom mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOneColumn(t *testing.T) {
	input := "1\nHT\nCBT"
	got, err := TabStopPanel(input)
	if err != nil {
		t.Fatalf("one column: valid input rejected: %v", err)
	}
	want := "0,0"
	if got != want {
		t.Errorf("one column mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadPosition(t *testing.T) {
	input := "8\nAT 8"
	got, err := TabStopPanel(input)
	if err == nil {
		t.Fatalf("bad position: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
