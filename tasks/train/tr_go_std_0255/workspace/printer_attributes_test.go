package printerattributes

import (
	"testing"
)

func TestSpecFirstDuplicate(t *testing.T) {
	input := "color\n05436f6c6f7208636f6c6f723d6f6e"
	got, err := PrinterAttributes(input)
	if err != nil {
		t.Fatalf("first duplicate: valid input rejected: %v", err)
	}
	want := "flag"
	if got != want {
		t.Errorf("first duplicate mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPresentEmpty(t *testing.T) {
	input := "duplex\n074475706c65783d"
	got, err := PrinterAttributes(input)
	if err != nil {
		t.Fatalf("present empty: valid input rejected: %v", err)
	}
	want := "value:"
	if got != want {
		t.Errorf("present empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissing(t *testing.T) {
	input := "id\n066e616d653d7800"
	got, err := PrinterAttributes(input)
	if err != nil {
		t.Fatalf("missing: valid input rejected: %v", err)
	}
	want := "missing"
	if got != want {
		t.Errorf("missing mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTruncatedAfterMatching(t *testing.T) {
	input := "p\n04503d6f6b0478"
	got, err := PrinterAttributes(input)
	if err == nil {
		t.Fatalf("truncated after matching: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
