package taggedcaption

import (
	"testing"
)

func TestAdditionalPositionZeroEmpty(t *testing.T) {
	input := "30058000810100"
	got, err := TaggedCaption(input)
	if err != nil {
		t.Fatalf("position zero empty: valid input rejected: %v", err)
	}
	want := "0:"
	if got != want {
		t.Errorf("position zero empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalWrongClass(t *testing.T) {
	input := "30020100"
	got, err := TaggedCaption(input)
	if err == nil {
		t.Fatalf("wrong class: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalUnexpectedTail(t *testing.T) {
	input := "3002800000"
	got, err := TaggedCaption(input)
	if err == nil {
		t.Fatalf("unexpected tail: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalDuplicate(t *testing.T) {
	input := "300480008000"
	got, err := TaggedCaption(input)
	if err == nil {
		t.Fatalf("duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
