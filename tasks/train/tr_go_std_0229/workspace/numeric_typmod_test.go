package numerictypmod

import (
	"testing"
)

func TestSpecNegativeScale(t *testing.T) {
	input := "788482"
	got, err := NumericTypmod(input)
	if err != nil {
		t.Fatalf("negative scale: valid input rejected: %v", err)
	}
	want := "numeric(12,-2)"
	if got != want {
		t.Errorf("negative scale mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecScaleAbovePrecision(t *testing.T) {
	input := "262155"
	got, err := NumericTypmod(input)
	if err != nil {
		t.Fatalf("scale above precision: valid input rejected: %v", err)
	}
	want := "numeric(4,7)"
	if got != want {
		t.Errorf("scale above precision mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoModifier(t *testing.T) {
	input := "-1"
	got, err := NumericTypmod(input)
	if err != nil {
		t.Fatalf("no modifier: valid input rejected: %v", err)
	}
	want := "numeric"
	if got != want {
		t.Errorf("no modifier mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecReservedBit(t *testing.T) {
	input := "329732"
	got, err := NumericTypmod(input)
	if err == nil {
		t.Fatalf("reserved bit: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
