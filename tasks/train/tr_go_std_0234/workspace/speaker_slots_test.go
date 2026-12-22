package speakerslots

import (
	"testing"
)

func TestSpecSparseMask(t *testing.T) {
	input := "3 405\nFL FR FC SR"
	got, err := SpeakerSlots(input)
	if err != nil {
		t.Fatalf("sparse mask: valid input rejected: %v", err)
	}
	want := "1,-,2,3"
	if got != want {
		t.Errorf("sparse mask mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMaskAbsent(t *testing.T) {
	input := "2 0\nCH2 FR CH1"
	got, err := SpeakerSlots(input)
	if err != nil {
		t.Fatalf("mask absent: valid input rejected: %v", err)
	}
	want := "2,-,1"
	if got != want {
		t.Errorf("mask absent mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecWrongCount(t *testing.T) {
	input := "2 7\nFC"
	got, err := SpeakerSlots(input)
	if err == nil {
		t.Fatalf("wrong count: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
