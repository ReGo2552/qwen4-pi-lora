package mortontiles

import (
	"testing"
)

func TestSpecSingleAxis(t *testing.T) {
	input := "E 2 0 2\nD 2 8"
	got, err := MortonTiles(input)
	if err != nil {
		t.Fatalf("single axis: valid input rejected: %v", err)
	}
	want := "8\n0,2"
	if got != want {
		t.Errorf("single axis mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAllBits(t *testing.T) {
	input := "E 16 65535 65535"
	got, err := MortonTiles(input)
	if err != nil {
		t.Fatalf("all bits: valid input rejected: %v", err)
	}
	want := "4294967295"
	if got != want {
		t.Errorf("all bits mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSmallerTile(t *testing.T) {
	input := "E 2 4 0"
	got, err := MortonTiles(input)
	if err == nil {
		t.Fatalf("smaller tile: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecLowest(t *testing.T) {
	input := "D 1 1"
	got, err := MortonTiles(input)
	if err != nil {
		t.Fatalf("lowest: valid input rejected: %v", err)
	}
	want := "1,0"
	if got != want {
		t.Errorf("lowest mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
