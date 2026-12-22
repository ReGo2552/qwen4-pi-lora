package droplabels

import (
	"testing"
)

func TestAdditionalEndOfDay(t *testing.T) {
	input := "E 2589407"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("end of day: valid input rejected: %v", err)
	}
	want := "23:59:59;29"
	if got != want {
		t.Errorf("end of day mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBeforeDrop(t *testing.T) {
	input := "E 1799"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("before drop: valid input rejected: %v", err)
	}
	want := "00:00:59;29"
	if got != want {
		t.Errorf("before drop mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSecondMinute(t *testing.T) {
	input := "E 3598"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("second minute: valid input rejected: %v", err)
	}
	want := "00:02:00;02"
	if got != want {
		t.Errorf("second minute mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSyntax(t *testing.T) {
	input := "D 0:01:00;02"
	got, err := DropLabels(input)
	if err == nil {
		t.Fatalf("syntax: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
