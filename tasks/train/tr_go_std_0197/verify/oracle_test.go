package repeatedcolumn

import (
	"testing"
)

func TestAdditionalNewRowAfterContinue(t *testing.T) {
	input := "{\"Levels\":[[0,3,3],[1,2,0],[0,1,0]]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("new row after continue: valid input rejected: %v", err)
	}
	want := "[[3,null],[]]"
	if got != want {
		t.Errorf("new row after continue mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalStrayValue(t *testing.T) {
	input := "{\"Levels\":[[0,1,1]]}"
	got, err := RepeatedColumn(input)
	if err == nil {
		t.Fatalf("stray value: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalNullRowRepeat(t *testing.T) {
	input := "{\"Levels\":[[0,0,0],[1,2,0]]}"
	got, err := RepeatedColumn(input)
	if err == nil {
		t.Fatalf("null row repeat: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
