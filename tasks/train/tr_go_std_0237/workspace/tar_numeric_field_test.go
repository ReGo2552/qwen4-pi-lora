package tarnumericfield

import (
	"testing"
)

func TestSpecNegativeOne(t *testing.T) {
	input := "ffff"
	got, err := TarNumericField(input)
	if err != nil {
		t.Fatalf("negative one: valid input rejected: %v", err)
	}
	want := "-1"
	if got != want {
		t.Errorf("negative one mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBinaryOne(t *testing.T) {
	input := "8001"
	got, err := TarNumericField(input)
	if err != nil {
		t.Fatalf("binary one: valid input rejected: %v", err)
	}
	want := "1"
	if got != want {
		t.Errorf("binary one mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOctal(t *testing.T) {
	input := "2031303000"
	got, err := TarNumericField(input)
	if err != nil {
		t.Fatalf("octal: valid input rejected: %v", err)
	}
	want := "64"
	if got != want {
		t.Errorf("octal mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmbeddedTerminator(t *testing.T) {
	input := "310032"
	got, err := TarNumericField(input)
	if err == nil {
		t.Fatalf("embedded terminator: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
