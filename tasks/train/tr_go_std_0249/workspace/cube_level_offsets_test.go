package cubeleveloffsets

import (
	"testing"
)

func TestSpecOneShortFacePerMip(t *testing.T) {
	input := "1 2\n03000000010203000100000007000000"
	got, err := CubeLevelOffsets(input)
	if err != nil {
		t.Fatalf("one short face per mip: valid input rejected: %v", err)
	}
	want := "4/12"
	if got != want {
		t.Errorf("one short face per mip mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCubePadded(t *testing.T) {
	input := "6 1\n01000000000000000100000002000000030000000400000005000000"
	got, err := CubeLevelOffsets(input)
	if err != nil {
		t.Fatalf("cube padded: valid input rejected: %v", err)
	}
	want := "4,8,12,16,20,24"
	if got != want {
		t.Errorf("cube padded mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExactWidth(t *testing.T) {
	input := "1 1\n0400000001020304"
	got, err := CubeLevelOffsets(input)
	if err != nil {
		t.Fatalf("exact width: valid input rejected: %v", err)
	}
	want := "4"
	if got != want {
		t.Errorf("exact width mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecShortPayload(t *testing.T) {
	input := "1 1\n0300000001"
	got, err := CubeLevelOffsets(input)
	if err == nil {
		t.Fatalf("short payload: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
