package clockedbuscapture

import (
	"testing"
)

func TestExtraSameTickPulseVanishes(t *testing.T) {
	input := "WIDTH 1\nclock 0 1\nclock 0 0"
	got, err := ClockedBusCapture(input)
	if err != nil {
		t.Fatalf("same tick pulse vanishes: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("same tick pulse vanishes: got %q; want %q", got, expected)
	}
}

func TestExtraLaterEnableNotRising(t *testing.T) {
	input := "WIDTH 2\nenable 1 0\nclock 2 1\nenable 3 1"
	got, err := ClockedBusCapture(input)
	if err != nil {
		t.Fatalf("later enable not rising: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("later enable not rising: got %q; want %q", got, expected)
	}
}

func TestExtraOutOfOrder(t *testing.T) {
	input := "WIDTH 1\nclock 2 0\ndata 1 0"
	got, err := ClockedBusCapture(input)
	if err == nil {
		t.Fatalf("invalid out of order: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraWidthTwice(t *testing.T) {
	input := "WIDTH 1\nWIDTH 1"
	got, err := ClockedBusCapture(input)
	if err == nil {
		t.Fatalf("invalid width twice: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
