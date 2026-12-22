package packedmetric

import (
	"testing"
)

func TestAdditionalSegments(t *testing.T) {
	input := "1a01101a00180f"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("segments: valid input rejected: %v", err)
	}
	want := "8 -8"
	if got != want {
		t.Errorf("segments mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNoncanonicalIncomplete(t *testing.T) {
	input := "1880"
	got, err := PackedMetric(input)
	if err == nil {
		t.Fatalf("noncanonical incomplete: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalSkipFixed64(t *testing.T) {
	input := "0900000000000000001803"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("skip fixed64: valid input rejected: %v", err)
	}
	want := "-2"
	if got != want {
		t.Errorf("skip fixed64 mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalWrongWire(t *testing.T) {
	input := "1dabababab"
	got, err := PackedMetric(input)
	if err == nil {
		t.Fatalf("wrong wire: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
