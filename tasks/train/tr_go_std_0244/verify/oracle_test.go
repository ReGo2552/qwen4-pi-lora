package posixzonecard

import (
	"testing"
)

func TestAdditionalFractionalWest(t *testing.T) {
	input := "NST3:30NDT"
	got, err := PosixZoneCard(input)
	if err != nil {
		t.Fatalf("fractional west: valid input rejected: %v", err)
	}
	want := "NST=-12600;NDT=-9000"
	if got != want {
		t.Errorf("fractional west mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSeconds(t *testing.T) {
	input := "LMT0:03:17"
	got, err := PosixZoneCard(input)
	if err != nil {
		t.Fatalf("seconds: valid input rejected: %v", err)
	}
	want := "LMT=-197"
	if got != want {
		t.Errorf("seconds mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalTransitionSuffixUnsupported(t *testing.T) {
	input := "EST5EDT,M3.2.0"
	got, err := PosixZoneCard(input)
	if err == nil {
		t.Fatalf("transition suffix unsupported: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
