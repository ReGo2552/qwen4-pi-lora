package isobmfftopboxes

import (
	"testing"
)

func TestExtraTwoBoxes(t *testing.T) {
	input := "000000087769646500000000667265652e"
	got, err := IsobmffTopboxes(input)
	if err != nil {
		t.Fatalf("two boxes: %v", err)
	}
	const expected = "wide@8+0 free@16+1"
	if got != expected {
		t.Errorf("two boxes: got %q; want %q", got, expected)
	}
}

func TestExtraBadType(t *testing.T) {
	input := "0000000800616263"
	got, err := IsobmffTopboxes(input)
	if err == nil {
		t.Fatalf("invalid bad type: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOverflow(t *testing.T) {
	input := "0000000166726565ffffffffffffffff"
	got, err := IsobmffTopboxes(input)
	if err == nil {
		t.Fatalf("invalid overflow: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
