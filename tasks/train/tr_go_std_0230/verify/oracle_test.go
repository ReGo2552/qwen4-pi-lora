package damagedlabels

import (
	"testing"
)

func TestAdditionalSplitByValidReplacement(t *testing.T) {
	input := "80efbfbdff"
	got, err := DamagedLabels(input)
	if err != nil {
		t.Fatalf("split by valid replacement: valid input rejected: %v", err)
	}
	want := "[bad]�[bad]|2"
	if got != want {
		t.Errorf("split by valid replacement mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalAllValid(t *testing.T) {
	input := "e29883"
	got, err := DamagedLabels(input)
	if err != nil {
		t.Fatalf("all valid: valid input rejected: %v", err)
	}
	want := "☃|0"
	if got != want {
		t.Errorf("all valid mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalEmpty(t *testing.T) {
	input := ""
	got, err := DamagedLabels(input)
	if err != nil {
		t.Fatalf("empty: valid input rejected: %v", err)
	}
	want := "|0"
	if got != want {
		t.Errorf("empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
