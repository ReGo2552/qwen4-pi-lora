package bdfbearing

import (
	"testing"
)

func TestRegularTopBearing(t *testing.T) {
	input := "STARTCHAR note\nBBX 9 3 -2 -1\nBITMAP\n0080\n0000\n0000\nENDCHAR"
	got, err := BdfBearing(input)
	if err != nil {
		t.Fatalf("top bearing: %v", err)
	}
	const expected = "6,1..6,1"
	if got != expected {
		t.Errorf("top bearing: got %q; want %q", got, expected)
	}
}

func TestRegularPaddingNotInk(t *testing.T) {
	input := "STARTCHAR note\nBBX 5 1 0 0\nBITMAP\n07\nENDCHAR"
	got, err := BdfBearing(input)
	if err != nil {
		t.Fatalf("padding not ink: %v", err)
	}
	const expected = "empty"
	if got != expected {
		t.Errorf("padding not ink: got %q; want %q", got, expected)
	}
}

func TestRegularShortBitRow(t *testing.T) {
	input := "STARTCHAR note\nBBX 9 1 0 0\nBITMAP\n80\nENDCHAR"
	got, err := BdfBearing(input)
	if err == nil {
		t.Fatalf("invalid short bit row: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularBottom(t *testing.T) {
	input := "STARTCHAR note\nBBX 8 2 1 -2\nBITMAP\n00\n40\nENDCHAR"
	got, err := BdfBearing(input)
	if err != nil {
		t.Fatalf("bottom: %v", err)
	}
	const expected = "2,-2..2,-2"
	if got != expected {
		t.Errorf("bottom: got %q; want %q", got, expected)
	}
}
