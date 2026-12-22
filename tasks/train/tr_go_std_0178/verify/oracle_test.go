package doubleoutvisit

import (
	"testing"
)

func TestAdditionalOneLeft(t *testing.T) {
	input := "21\nS5 S15"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("one left: valid input rejected: %v", err)
	}
	want := "21"
	if got != want {
		t.Errorf("one left mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSingleZero(t *testing.T) {
	input := "20\nS20"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("single zero: valid input rejected: %v", err)
	}
	want := "20"
	if got != want {
		t.Errorf("single zero mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalPartialAndBull(t *testing.T) {
	input := "65\nS15 DB"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("partial and bull: valid input rejected: %v", err)
	}
	want := "0"
	if got != want {
		t.Errorf("partial and bull mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalFourThrows(t *testing.T) {
	input := "80\nS1 S1 S1 S1"
	got, err := DoubleOutVisit(input)
	if err == nil {
		t.Fatalf("four throws: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
