package spoolejection

import (
	"testing"
)

func TestAdditionalSkippedBlank(t *testing.T) {
	input := "MODE Duplex\nPAGE 1\n\nMODE duplex\nPAGE 2\nPAGE 3"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("skipped blank: valid input rejected: %v", err)
	}
	want := "1/2 3/-"
	if got != want {
		t.Errorf("skipped blank mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalWeirdMode(t *testing.T) {
	input := "MODE one"
	got, err := SpoolEjection(input)
	if err == nil {
		t.Fatalf("weird mode: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTrailingArguments(t *testing.T) {
	input := "FLUSH 2"
	got, err := SpoolEjection(input)
	if err == nil {
		t.Fatalf("trailing arguments: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
