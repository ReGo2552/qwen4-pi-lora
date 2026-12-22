package posixzonecard

import (
	"testing"
)

func TestSpecWesternDefault(t *testing.T) {
	input := "EST5EDT"
	got, err := PosixZoneCard(input)
	if err != nil {
		t.Fatalf("western default: valid input rejected: %v", err)
	}
	want := "EST=-18000;EDT=-14400"
	if got != want {
		t.Errorf("western default mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEasternFractional(t *testing.T) {
	input := "<+0545>-5:45"
	got, err := PosixZoneCard(input)
	if err != nil {
		t.Fatalf("eastern fractional: valid input rejected: %v", err)
	}
	want := "+0545=20700"
	if got != want {
		t.Errorf("eastern fractional mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExplicitDaylight(t *testing.T) {
	input := "ABC-1DEF-1:30"
	got, err := PosixZoneCard(input)
	if err != nil {
		t.Fatalf("explicit daylight: valid input rejected: %v", err)
	}
	want := "ABC=3600;DEF=5400"
	if got != want {
		t.Errorf("explicit daylight mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadMinutes(t *testing.T) {
	input := "ABC1:75"
	got, err := PosixZoneCard(input)
	if err == nil {
		t.Fatalf("bad minutes: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
