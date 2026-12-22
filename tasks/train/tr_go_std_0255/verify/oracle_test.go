package printerattributes

import (
	"testing"
)

func TestAdditionalEqualsInValue(t *testing.T) {
	input := "a\n05413d783d7903613d7a"
	got, err := PrinterAttributes(input)
	if err != nil {
		t.Fatalf("equals in value: valid input rejected: %v", err)
	}
	want := "value:783d79"
	if got != want {
		t.Errorf("equals in value mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInvalidKey(t *testing.T) {
	input := "k\n023d78"
	got, err := PrinterAttributes(input)
	if err == nil {
		t.Fatalf("invalid key: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalEmptyRdata(t *testing.T) {
	input := "unit\n"
	got, err := PrinterAttributes(input)
	if err != nil {
		t.Fatalf("empty rdata: valid input rejected: %v", err)
	}
	want := "missing"
	if got != want {
		t.Errorf("empty rdata mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
