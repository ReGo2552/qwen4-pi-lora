package flvtagclock

import (
	"testing"
)

func TestSpecUpperClock(t *testing.T) {
	input := "090000020000050100000001020000000d"
	got, err := FlvTagClock(input)
	if err != nil {
		t.Fatalf("upper clock: valid input rejected: %v", err)
	}
	want := "9@16777221+2"
	if got != want {
		t.Errorf("upper clock mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSeveral(t *testing.T) {
	input := "0800000000000b000000000000000b120000010001fc00000000030000000c"
	got, err := FlvTagClock(input)
	if err != nil {
		t.Fatalf("several: valid input rejected: %v", err)
	}
	want := "8@11+0,18@508+1"
	if got != want {
		t.Errorf("several mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMismatchedTrailer(t *testing.T) {
	input := "080000000000010000000000000000"
	got, err := FlvTagClock(input)
	if err == nil {
		t.Fatalf("mismatched trailer: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
