package endingitinerary

import (
	"testing"
)

func TestAdditionalSecondEndingWithoutRepeat(t *testing.T) {
	input := "<score-partwise><part><measure number=\"3\"><barline><ending number=\"2\" type=\"start\"/></barline></measure><measure number=\"7\"></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err != nil {
		t.Fatalf("second ending without repeat: valid input rejected: %v", err)
	}
	want := "7"
	if got != want {
		t.Errorf("second ending without repeat mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnmarkedJump(t *testing.T) {
	input := "<score-partwise><part><measure number=\"5\"></measure><measure number=\"9\"><barline><repeat direction=\"backward\"/></barline></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err != nil {
		t.Fatalf("unmarked jump: valid input rejected: %v", err)
	}
	want := "5 9 5 9"
	if got != want {
		t.Errorf("unmarked jump mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDuplicate(t *testing.T) {
	input := "<score-partwise><part><measure number=\"2\"></measure><measure number=\"2\"></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err == nil {
		t.Fatalf("duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalNested(t *testing.T) {
	input := "<score-partwise><part><measure number=\"1\"><barline><repeat direction=\"forward\"/></barline></measure><measure number=\"4\"><barline><repeat direction=\"forward\"/></barline></measure><measure number=\"6\"><barline><repeat direction=\"backward\"/></barline></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err == nil {
		t.Fatalf("nested: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
