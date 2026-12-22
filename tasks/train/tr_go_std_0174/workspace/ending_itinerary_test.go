package endingitinerary

import (
	"testing"
)

func TestSpecExplicitRepeat(t *testing.T) {
	input := "<score-partwise><part><measure number=\"4\"><barline><repeat direction=\"forward\"/></barline></measure><measure number=\"9\"><barline><repeat direction=\"backward\"/></barline></measure><measure number=\"20\"></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err != nil {
		t.Fatalf("explicit repeat: valid input rejected: %v", err)
	}
	want := "4 9 4 9 20"
	if got != want {
		t.Errorf("explicit repeat mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFirstAndSecond(t *testing.T) {
	input := "<score-partwise><part><measure number=\"5\"></measure><measure number=\"7\"><barline><ending number=\"1\" type=\"start\"/></barline><barline><repeat direction=\"backward\"/></barline></measure><measure number=\"8\"><barline><ending number=\"2\" type=\"start\"/></barline></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err != nil {
		t.Fatalf("first and second: valid input rejected: %v", err)
	}
	want := "5 7 5 8"
	if got != want {
		t.Errorf("first and second mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoRepeat(t *testing.T) {
	input := "<score-partwise><part><measure number=\"1\"></measure><measure number=\"2\"></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err != nil {
		t.Fatalf("no repeat: valid input rejected: %v", err)
	}
	want := "1 2"
	if got != want {
		t.Errorf("no repeat mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNewRepeat(t *testing.T) {
	input := "<score-partwise><part><measure number=\"1\"><barline><repeat direction=\"forward\"/></barline><barline><repeat direction=\"backward\"/></barline></measure><measure number=\"2\"><barline><repeat direction=\"forward\"/></barline><barline><repeat direction=\"backward\"/></barline></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err != nil {
		t.Fatalf("new repeat: valid input rejected: %v", err)
	}
	want := "1 1 2 2"
	if got != want {
		t.Errorf("new repeat mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOpenPair(t *testing.T) {
	input := "<score-partwise><part><measure number=\"1\"><barline><repeat direction=\"forward\"/></barline></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err == nil {
		t.Fatalf("open pair: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBadEnding(t *testing.T) {
	input := "<score-partwise><part><measure number=\"3\"><barline><ending number=\"3\" type=\"start\"/></barline></measure></part></score-partwise>"
	got, err := EndingItinerary(input)
	if err == nil {
		t.Fatalf("bad ending: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
