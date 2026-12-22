package tarnumericfield

import (
	"testing"
)

func TestAdditionalMinimum7Bit(t *testing.T) {
	input := "c0"
	got, err := TarNumericField(input)
	if err != nil {
		t.Fatalf("minimum 7 bit: valid input rejected: %v", err)
	}
	want := "-64"
	if got != want {
		t.Errorf("minimum 7 bit mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalLongPositive(t *testing.T) {
	input := "80ffffffffffffffffffffff"
	got, err := TarNumericField(input)
	if err != nil {
		t.Fatalf("long positive: valid input rejected: %v", err)
	}
	want := "309485009821345068724781055"
	if got != want {
		t.Errorf("long positive mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadDigit(t *testing.T) {
	input := "39"
	got, err := TarNumericField(input)
	if err == nil {
		t.Fatalf("bad digit: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
