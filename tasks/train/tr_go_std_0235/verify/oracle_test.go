package stopfixup

import (
	"testing"
)

func TestAdditionalSingleGroup(t *testing.T) {
	input := "5 _ _ 10"
	got, err := StopFixup(input)
	if err != nil {
		t.Fatalf("single group: valid input rejected: %v", err)
	}
	want := "5 20/3 25/3 10"
	if got != want {
		t.Errorf("single group mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRepeated(t *testing.T) {
	input := "40 _ 40"
	got, err := StopFixup(input)
	if err != nil {
		t.Fatalf("repeated: valid input rejected: %v", err)
	}
	want := "40 40 40"
	if got != want {
		t.Errorf("repeated mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOneStop(t *testing.T) {
	input := "_"
	got, err := StopFixup(input)
	if err == nil {
		t.Fatalf("one stop: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
