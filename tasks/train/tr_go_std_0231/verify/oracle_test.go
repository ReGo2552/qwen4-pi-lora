package mortontiles

import (
	"testing"
)

func TestAdditionalAsymmetric(t *testing.T) {
	input := "E 3 3 5\nD 3 39"
	got, err := MortonTiles(input)
	if err != nil {
		t.Fatalf("asymmetric: valid input rejected: %v", err)
	}
	want := "39\n3,5"
	if got != want {
		t.Errorf("asymmetric mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInvalidAddress(t *testing.T) {
	input := "D 8 65536"
	got, err := MortonTiles(input)
	if err == nil {
		t.Fatalf("invalid address: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalNegativeCoordinate(t *testing.T) {
	input := "E 1 -1 0"
	got, err := MortonTiles(input)
	if err == nil {
		t.Fatalf("negative coordinate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
