package ihexlinearmap

import (
	"testing"
)

func TestRegularChangeBase(t *testing.T) {
	input := ":020000040002F8\n:0100030041BB\n:020000040001F9\n:0100050042B8\n:00000001FF"
	got, err := IhexLinearMap(input)
	if err != nil {
		t.Fatalf("change base: %v", err)
	}
	const expected = "00010005=42 00020003=41"
	if got != expected {
		t.Errorf("change base: got %q; want %q", got, expected)
	}
}

func TestRegularSameByteTwice(t *testing.T) {
	input := ":0100010010EE\n:0100010010EE\n:00000001FF"
	got, err := IhexLinearMap(input)
	if err != nil {
		t.Fatalf("same byte twice: %v", err)
	}
	const expected = "00000001=10"
	if got != expected {
		t.Errorf("same byte twice: got %q; want %q", got, expected)
	}
}

func TestRegularBadChecksum(t *testing.T) {
	input := ":0000000100"
	got, err := IhexLinearMap(input)
	if err == nil {
		t.Fatalf("invalid bad checksum: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
