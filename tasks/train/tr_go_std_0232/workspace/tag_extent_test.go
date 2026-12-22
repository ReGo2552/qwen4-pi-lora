package tagextent

import (
	"testing"
)

func TestSpecMultipleSizeOctets(t *testing.T) {
	input := "49443304000000000102"
	got, err := TagExtent(input)
	if err != nil {
		t.Fatalf("multiple size octets: valid input rejected: %v", err)
	}
	want := "140"
	if got != want {
		t.Errorf("multiple size octets mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecV24Footer(t *testing.T) {
	input := "49443304001000000003"
	got, err := TagExtent(input)
	if err != nil {
		t.Fatalf("v24 footer: valid input rejected: %v", err)
	}
	want := "23"
	if got != want {
		t.Errorf("v24 footer mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecV23NoFooter(t *testing.T) {
	input := "49443303001000000000"
	got, err := TagExtent(input)
	if err == nil {
		t.Fatalf("v23 no footer: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecHighBit(t *testing.T) {
	input := "49443304000000000080"
	got, err := TagExtent(input)
	if err == nil {
		t.Fatalf("high bit: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
