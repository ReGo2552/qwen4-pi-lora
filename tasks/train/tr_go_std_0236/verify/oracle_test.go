package icondirectory

import (
	"testing"
)

func TestAdditionalRectVersusFull(t *testing.T) {
	input := "256\n0000010002000040000001002000000000000000000000000000010008000000000000000000"
	got, err := IconDirectory(input)
	if err != nil {
		t.Fatalf("rect versus full: valid input rejected: %v", err)
	}
	want := "1:256:8"
	if got != want {
		t.Errorf("rect versus full mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalFirstTie(t *testing.T) {
	input := "32\n0000010002002020000001000800000000000000000020200000010008000000000000000000"
	got, err := IconDirectory(input)
	if err != nil {
		t.Fatalf("first tie: valid input rejected: %v", err)
	}
	want := "0:32:8"
	if got != want {
		t.Errorf("first tie mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadFile(t *testing.T) {
	input := "10\n000000"
	got, err := IconDirectory(input)
	if err == nil {
		t.Fatalf("bad file: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
