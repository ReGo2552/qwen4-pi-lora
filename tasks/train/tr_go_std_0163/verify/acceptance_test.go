package xcolorscaling

import (
	"testing"
)

func TestExtraThirds(t *testing.T) {
	input := "rgb:8/8/8"
	got, err := X11ColorScaling(input)
	if err != nil {
		t.Fatalf("thirds: %v", err)
	}
	const expected = "#888888888888"
	if got != expected {
		t.Errorf("thirds: got %q; want %q", got, expected)
	}
}

func TestExtraThreeDigits(t *testing.T) {
	input := "rgb:abc/fff/000"
	got, err := X11ColorScaling(input)
	if err != nil {
		t.Fatalf("three digits: %v", err)
	}
	const expected = "#abcaffff0000"
	if got != expected {
		t.Errorf("three digits: got %q; want %q", got, expected)
	}
}

func TestExtraBadPrefix(t *testing.T) {
	input := "#123456"
	got, err := X11ColorScaling(input)
	if err == nil {
		t.Fatalf("invalid bad prefix: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
