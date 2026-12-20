package bdfbearing

import (
	"testing"
)

func TestExtraBothAxes(t *testing.T) {
	input := "STARTCHAR note\nBBX 6 3 -3 -4\nBITMAP\n80\n00\n04\nENDCHAR"
	got, err := BdfBearing(input)
	if err != nil {
		t.Fatalf("both axes: %v", err)
	}
	const expected = "-3,-4..2,-2"
	if got != expected {
		t.Errorf("both axes: got %q; want %q", got, expected)
	}
}

func TestExtraInvalidHex(t *testing.T) {
	input := "STARTCHAR note\nBBX 8 1 0 0\nBITMAP\nxy\nENDCHAR"
	got, err := BdfBearing(input)
	if err == nil {
		t.Fatalf("invalid invalid hex: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraWrongHeight(t *testing.T) {
	input := "STARTCHAR note\nBBX 8 2 0 0\nBITMAP\n00\nENDCHAR"
	got, err := BdfBearing(input)
	if err == nil {
		t.Fatalf("invalid wrong height: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraAllBlank(t *testing.T) {
	input := "STARTCHAR note\nBBX 1 1 7 9\nBITMAP\n00\nENDCHAR"
	got, err := BdfBearing(input)
	if err != nil {
		t.Fatalf("all blank: %v", err)
	}
	const expected = "empty"
	if got != expected {
		t.Errorf("all blank: got %q; want %q", got, expected)
	}
}
