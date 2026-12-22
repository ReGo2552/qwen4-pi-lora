package damagedlabels

import (
	"testing"
)

func TestSpecValidReplacement(t *testing.T) {
	input := "efbfbd"
	got, err := DamagedLabels(input)
	if err != nil {
		t.Fatalf("valid replacement: valid input rejected: %v", err)
	}
	want := "�|0"
	if got != want {
		t.Errorf("valid replacement mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTwoGroups(t *testing.T) {
	input := "fffe41c080"
	got, err := DamagedLabels(input)
	if err != nil {
		t.Fatalf("two groups: valid input rejected: %v", err)
	}
	want := "[bad]A[bad]|4"
	if got != want {
		t.Errorf("two groups mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTruncatedSuffix(t *testing.T) {
	input := "6162e282"
	got, err := DamagedLabels(input)
	if err != nil {
		t.Fatalf("truncated suffix: valid input rejected: %v", err)
	}
	want := "ab[bad]|2"
	if got != want {
		t.Errorf("truncated suffix mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInvalidInput(t *testing.T) {
	input := "xf"
	got, err := DamagedLabels(input)
	if err == nil {
		t.Fatalf("invalid input: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
