package isobmfftopboxes

import (
	"testing"
)

func TestRegularExtendedHeader(t *testing.T) {
	input := "000000016672656500000000000000127879"
	got, err := IsobmffTopboxes(input)
	if err != nil {
		t.Fatalf("extended header: %v", err)
	}
	const expected = "free@16+2"
	if got != expected {
		t.Errorf("extended header: got %q; want %q", got, expected)
	}
}

func TestRegularUntilEnd(t *testing.T) {
	input := "000000006d646174616161"
	got, err := IsobmffTopboxes(input)
	if err != nil {
		t.Fatalf("until end: %v", err)
	}
	const expected = "mdat@8+3"
	if got != expected {
		t.Errorf("until end: got %q; want %q", got, expected)
	}
}

func TestRegularTinySize(t *testing.T) {
	input := "00000005736b6970"
	got, err := IsobmffTopboxes(input)
	if err == nil {
		t.Fatalf("invalid tiny size: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
