package xcolorscaling

import (
	"testing"
)

func TestRegularMixedWidths(t *testing.T) {
	input := "rgb:f/80/1234"
	got, err := X11ColorScaling(input)
	if err != nil {
		t.Fatalf("mixed widths: %v", err)
	}
	const expected = "#ffff80801234"
	if got != expected {
		t.Errorf("mixed widths: got %q; want %q", got, expected)
	}
}

func TestRegularDarkEndpoint(t *testing.T) {
	input := "rgb:0/00/000"
	got, err := X11ColorScaling(input)
	if err != nil {
		t.Fatalf("dark endpoint: %v", err)
	}
	const expected = "#000000000000"
	if got != expected {
		t.Errorf("dark endpoint: got %q; want %q", got, expected)
	}
}

func TestRegularBadWidth(t *testing.T) {
	input := "rgb:12345/1/1"
	got, err := X11ColorScaling(input)
	if err == nil {
		t.Fatalf("invalid bad width: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
