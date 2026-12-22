package timelinerepeat

import (
	"testing"
)

func TestSpecDefaultSequenceNumber(t *testing.T) {
	input := "{\"End\":4,\"StartNumber\":0,\"Timeline\":[{\"D\":2,\"R\":1}]}"
	got, err := TimelineRepeat(input)
	if err != nil {
		t.Fatalf("default sequence number: valid input rejected: %v", err)
	}
	want := "1@0+2,2@2+2"
	if got != want {
		t.Errorf("default sequence number mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRepeatBoundary(t *testing.T) {
	input := "{\"End\":10,\"StartNumber\":4,\"Timeline\":[{\"T\":0,\"D\":2,\"R\":-1},{\"T\":6,\"D\":4,\"R\":0}]}"
	got, err := TimelineRepeat(input)
	if err != nil {
		t.Fatalf("repeat boundary: valid input rejected: %v", err)
	}
	want := "4@0+2,5@2+2,6@4+2,7@6+4"
	if got != want {
		t.Errorf("repeat boundary mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExplicitGap(t *testing.T) {
	input := "{\"End\":8,\"StartNumber\":3,\"Timeline\":[{\"T\":2,\"D\":2,\"R\":0},{\"T\":6,\"D\":1,\"R\":1}]}"
	got, err := TimelineRepeat(input)
	if err != nil {
		t.Fatalf("explicit gap: valid input rejected: %v", err)
	}
	want := "3@2+2,4@6+1,5@7+1"
	if got != want {
		t.Errorf("explicit gap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPeriodTail(t *testing.T) {
	input := "{\"End\":6,\"StartNumber\":1,\"Timeline\":[{\"D\":3,\"R\":-1}]}"
	got, err := TimelineRepeat(input)
	if err != nil {
		t.Fatalf("period tail: valid input rejected: %v", err)
	}
	want := "1@0+3,2@3+3"
	if got != want {
		t.Errorf("period tail mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFractionalTail(t *testing.T) {
	input := "{\"End\":4,\"StartNumber\":1,\"Timeline\":[{\"T\":1,\"D\":2,\"R\":-1}]}"
	got, err := TimelineRepeat(input)
	if err == nil {
		t.Fatalf("fractional tail: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoBoundedSuccessor(t *testing.T) {
	input := "{\"End\":4,\"StartNumber\":1,\"Timeline\":[{\"D\":1,\"R\":-1},{\"D\":2,\"R\":0}]}"
	got, err := TimelineRepeat(input)
	if err == nil {
		t.Fatalf("no bounded successor: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
