package flvtagclock

import (
	"testing"
)

func TestAdditionalUnsignedMax(t *testing.T) {
	input := "12000000ffffffff0000000000000b"
	got, err := FlvTagClock(input)
	if err != nil {
		t.Fatalf("unsigned max: valid input rejected: %v", err)
	}
	want := "18@4294967295+0"
	if got != want {
		t.Errorf("unsigned max mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalWrongType(t *testing.T) {
	input := "0400000100000700000000010000000c"
	got, err := FlvTagClock(input)
	if err == nil {
		t.Fatalf("wrong type: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalEmptyData(t *testing.T) {
	input := ""
	got, err := FlvTagClock(input)
	if err != nil {
		t.Fatalf("empty data: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty data mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
