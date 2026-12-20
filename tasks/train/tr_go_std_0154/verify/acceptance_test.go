package mappedaddressrollup

import (
	"testing"
)

func TestExtraMappedHex(t *testing.T) {
	input := "::ffff:c000:201\n192.0.2.1"
	got, err := MappedAddressRollup(input)
	if err != nil {
		t.Fatalf("mapped hex: %v", err)
	}
	const expected = "192.0.2.1=2"
	if got != expected {
		t.Errorf("mapped hex: got %q; want %q", got, expected)
	}
}

func TestExtraCompatibleNotMapped(t *testing.T) {
	input := "::c000:201\n192.0.2.1"
	got, err := MappedAddressRollup(input)
	if err != nil {
		t.Fatalf("compatible not mapped: %v", err)
	}
	const expected = "192.0.2.1=1\n::c000:201=1"
	if got != expected {
		t.Errorf("compatible not mapped: got %q; want %q", got, expected)
	}
}

func TestExtraInvalidAddress(t *testing.T) {
	input := "192.0.2.300"
	got, err := MappedAddressRollup(input)
	if err == nil {
		t.Fatalf("invalid invalid address: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBlank(t *testing.T) {
	input := ""
	got, err := MappedAddressRollup(input)
	if err != nil {
		t.Fatalf("blank: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("blank: got %q; want %q", got, expected)
	}
}
