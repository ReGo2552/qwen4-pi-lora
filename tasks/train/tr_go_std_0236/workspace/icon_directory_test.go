package icondirectory

import (
	"testing"
)

func TestSpecLargeEntry(t *testing.T) {
	input := "128\n0000010002004040000001002000000000000000000000000000010020000000000000000000"
	got, err := IconDirectory(input)
	if err != nil {
		t.Fatalf("large entry: valid input rejected: %v", err)
	}
	want := "1:256:32"
	if got != want {
		t.Errorf("large entry mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBitDepth(t *testing.T) {
	input := "24\n000001000300202000000100080000000000000000002020000001001800000000000000000030300000010020000000000000000000"
	got, err := IconDirectory(input)
	if err != nil {
		t.Fatalf("bit depth: valid input rejected: %v", err)
	}
	want := "1:32:24"
	if got != want {
		t.Errorf("bit depth mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFallbackSmaller(t *testing.T) {
	input := "100\n0000010002003030000001002000000000000000000040400000010008000000000000000000"
	got, err := IconDirectory(input)
	if err != nil {
		t.Fatalf("fallback smaller: valid input rejected: %v", err)
	}
	want := "1:64:8"
	if got != want {
		t.Errorf("fallback smaller mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoSquare(t *testing.T) {
	input := "10\n00000100010008100000010008000000000000000000"
	got, err := IconDirectory(input)
	if err == nil {
		t.Fatalf("no square: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
