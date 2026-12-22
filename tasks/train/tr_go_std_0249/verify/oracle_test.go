package cubeleveloffsets

import (
	"testing"
)

func TestAdditionalTwoCubeLevels(t *testing.T) {
	input := "6 2\n0500000000000000000000000101010101000000020202020200000003030303030000000404040404000000050505050500000001000000000000000100000002000000030000000400000005000000"
	got, err := CubeLevelOffsets(input)
	if err != nil {
		t.Fatalf("two cube levels: valid input rejected: %v", err)
	}
	want := "4,12,20,28,36,44/56,60,64,68,72,76"
	if got != want {
		t.Errorf("two cube levels mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadShape(t *testing.T) {
	input := "3 1\n00000000"
	got, err := CubeLevelOffsets(input)
	if err == nil {
		t.Fatalf("bad shape: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTail(t *testing.T) {
	input := "1 1\n040000000000000076"
	got, err := CubeLevelOffsets(input)
	if err == nil {
		t.Fatalf("tail: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
