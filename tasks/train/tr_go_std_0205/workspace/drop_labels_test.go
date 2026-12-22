package droplabels

import (
	"testing"
)

func TestSpecTenMinutePoint(t *testing.T) {
	input := "D 00:10:00;00"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("ten minute point: valid input rejected: %v", err)
	}
	want := "17982"
	if got != want {
		t.Errorf("ten minute point mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFirstDrop(t *testing.T) {
	input := "E 1800"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("first drop: valid input rejected: %v", err)
	}
	want := "00:01:00;02"
	if got != want {
		t.Errorf("first drop mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNearHour(t *testing.T) {
	input := "D 01:00:00;00\nE 107892"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("near hour: valid input rejected: %v", err)
	}
	want := "107892\n01:00:00;00"
	if got != want {
		t.Errorf("near hour mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecZero(t *testing.T) {
	input := "D 00:00:00;00"
	got, err := DropLabels(input)
	if err != nil {
		t.Fatalf("zero: valid input rejected: %v", err)
	}
	want := "0"
	if got != want {
		t.Errorf("zero mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDroppedNumber(t *testing.T) {
	input := "D 00:01:00;01"
	got, err := DropLabels(input)
	if err == nil {
		t.Fatalf("dropped number: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecOutOfDay(t *testing.T) {
	input := "E 2589408"
	got, err := DropLabels(input)
	if err == nil {
		t.Fatalf("out of day: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
