package stopfixup

import (
	"testing"
)

func TestSpecThreeGaps(t *testing.T) {
	input := "_ _ _ _"
	got, err := StopFixup(input)
	if err != nil {
		t.Fatalf("three gaps: valid input rejected: %v", err)
	}
	want := "0 100/3 200/3 100"
	if got != want {
		t.Errorf("three gaps mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDecliningEndpoints(t *testing.T) {
	input := "30 _ 15 _ 50"
	got, err := StopFixup(input)
	if err != nil {
		t.Fatalf("declining endpoints: valid input rejected: %v", err)
	}
	want := "30 30 30 40 50"
	if got != want {
		t.Errorf("declining endpoints mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFullyExplicit(t *testing.T) {
	input := "30 45"
	got, err := StopFixup(input)
	if err != nil {
		t.Fatalf("fully explicit: valid input rejected: %v", err)
	}
	want := "30 45"
	if got != want {
		t.Errorf("fully explicit mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInvalid(t *testing.T) {
	input := "0 105"
	got, err := StopFixup(input)
	if err == nil {
		t.Fatalf("invalid: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
