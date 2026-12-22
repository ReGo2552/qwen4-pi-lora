package taggedcaption

import (
	"testing"
)

func TestSpecEmptyTitle(t *testing.T) {
	input := "30028000"
	got, err := TaggedCaption(input)
	if err != nil {
		t.Fatalf("empty title: valid input rejected: %v", err)
	}
	want := "0:"
	if got != want {
		t.Errorf("empty title mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrderedDifferently(t *testing.T) {
	input := "3006810107800151"
	got, err := TaggedCaption(input)
	if err != nil {
		t.Fatalf("ordered differently: valid input rejected: %v", err)
	}
	want := "7:Q"
	if got != want {
		t.Errorf("ordered differently mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoPosition(t *testing.T) {
	input := "30048002c3a9"
	got, err := TaggedCaption(input)
	if err != nil {
		t.Fatalf("no position: valid input rejected: %v", err)
	}
	want := "0:é"
	if got != want {
		t.Errorf("no position mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoCaption(t *testing.T) {
	input := "3003810101"
	got, err := TaggedCaption(input)
	if err == nil {
		t.Fatalf("no caption: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
