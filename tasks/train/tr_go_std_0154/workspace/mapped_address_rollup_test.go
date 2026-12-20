package mappedaddressrollup

import (
	"testing"
)

func TestRegularMappedAndOrdinary(t *testing.T) {
	input := "::ffff:192.0.2.9\n192.0.2.9\n2001:db8::1"
	got, err := MappedAddressRollup(input)
	if err != nil {
		t.Fatalf("mapped and ordinary: %v", err)
	}
	const expected = "192.0.2.9=2\n2001:db8::1=1"
	if got != expected {
		t.Errorf("mapped and ordinary: got %q; want %q", got, expected)
	}
}

func TestRegularNumericIpv4(t *testing.T) {
	input := "192.0.2.11\n192.0.2.2"
	got, err := MappedAddressRollup(input)
	if err != nil {
		t.Fatalf("numeric ipv4: %v", err)
	}
	const expected = "192.0.2.2=1\n192.0.2.11=1"
	if got != expected {
		t.Errorf("numeric ipv4: got %q; want %q", got, expected)
	}
}

func TestRegularZonedInput(t *testing.T) {
	input := "fe80::1%test"
	got, err := MappedAddressRollup(input)
	if err == nil {
		t.Fatalf("invalid zoned input: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
