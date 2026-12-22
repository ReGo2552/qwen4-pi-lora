package packedmetric

import (
	"testing"
)

func TestSpecEmptyPacked(t *testing.T) {
	input := "1a001802"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("empty packed: valid input rejected: %v", err)
	}
	want := "1"
	if got != want {
		t.Errorf("empty packed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSignedZigzag(t *testing.T) {
	input := "1a03030504"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("signed zigzag: valid input rejected: %v", err)
	}
	want := "-2 -3 2"
	if got != want {
		t.Errorf("signed zigzag mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMixedWire(t *testing.T) {
	input := "18011a0202001806"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("mixed wire: valid input rejected: %v", err)
	}
	want := "-1 1 0 3"
	if got != want {
		t.Errorf("mixed wire mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSkipUnknown(t *testing.T) {
	input := "0d180102031804"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("skip unknown: valid input rejected: %v", err)
	}
	want := "2"
	if got != want {
		t.Errorf("skip unknown mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFieldZero(t *testing.T) {
	input := "0001"
	got, err := PackedMetric(input)
	if err == nil {
		t.Fatalf("field zero: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecPackedShort(t *testing.T) {
	input := "1a0280"
	got, err := PackedMetric(input)
	if err == nil {
		t.Fatalf("packed short: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecUnknownLengthDelimitedTagContainsApparentSample(t *testing.T) {
	input := "12031801001802"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("unknown length delimited tag contains apparent sample: valid input rejected: %v", err)
	}
	want := "1"
	if got != want {
		t.Errorf("unknown length delimited tag contains apparent sample mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMostNegativeSignedWord(t *testing.T) {
	input := "18ffffffff0f"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("most negative signed word: valid input rejected: %v", err)
	}
	want := "-2147483648"
	if got != want {
		t.Errorf("most negative signed word mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMaximumPositiveSignedWord(t *testing.T) {
	input := "1a05feffffff0f"
	got, err := PackedMetric(input)
	if err != nil {
		t.Fatalf("maximum positive signed word: valid input rejected: %v", err)
	}
	want := "2147483647"
	if got != want {
		t.Errorf("maximum positive signed word mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRejectUnfinishedValueInsideOtherwiseCompleteField(t *testing.T) {
	input := "1a0180"
	got, err := PackedMetric(input)
	if err == nil {
		t.Fatalf("reject unfinished value inside otherwise complete field: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecRejectOverflowDespiteValidOuterFraming(t *testing.T) {
	input := "188080808010"
	got, err := PackedMetric(input)
	if err == nil {
		t.Fatalf("reject overflow despite valid outer framing: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
