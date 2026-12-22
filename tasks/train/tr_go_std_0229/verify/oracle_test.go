package numerictypmod

import (
	"testing"
)

func TestAdditionalMultipleColumns(t *testing.T) {
	input := "-1\n65537052\n589828"
	got, err := NumericTypmod(input)
	if err != nil {
		t.Fatalf("multiple columns: valid input rejected: %v", err)
	}
	want := "numeric\nnumeric(1000,-1000)\nnumeric(9,0)"
	if got != want {
		t.Errorf("multiple columns mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadScale(t *testing.T) {
	input := "328720"
	got, err := NumericTypmod(input)
	if err == nil {
		t.Fatalf("bad scale: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalPrecisionZero(t *testing.T) {
	input := "4"
	got, err := NumericTypmod(input)
	if err == nil {
		t.Fatalf("precision zero: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalUnknownNegative(t *testing.T) {
	input := "-2"
	got, err := NumericTypmod(input)
	if err == nil {
		t.Fatalf("unknown negative: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
