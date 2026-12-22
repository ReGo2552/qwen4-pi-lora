package tagextent

import (
	"testing"
)

func TestAdditionalLargest(t *testing.T) {
	input := "4944330400007f7f7f7f"
	got, err := TagExtent(input)
	if err != nil {
		t.Fatalf("largest: valid input rejected: %v", err)
	}
	want := "268435465"
	if got != want {
		t.Errorf("largest mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalEmptyOrdinary(t *testing.T) {
	input := "49443303000000000000"
	got, err := TagExtent(input)
	if err != nil {
		t.Fatalf("empty ordinary: valid input rejected: %v", err)
	}
	want := "10"
	if got != want {
		t.Errorf("empty ordinary mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRevisionSentinel(t *testing.T) {
	input := "49443304ff0000000000"
	got, err := TagExtent(input)
	if err == nil {
		t.Fatalf("revision sentinel: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
