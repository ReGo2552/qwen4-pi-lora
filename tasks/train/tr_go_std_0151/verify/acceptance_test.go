package qoipalettehistory

import (
	"testing"
)

func TestExtraIndexedLiteral(t *testing.T) {
	input := "ff010203043e0e"
	got, err := QoiPaletteHistory(input)
	if err != nil {
		t.Fatalf("indexed literal: %v", err)
	}
	const expected = "01020304 00000000 01020304"
	if got != expected {
		t.Errorf("indexed literal: got %q; want %q", got, expected)
	}
}

func TestExtraZeroLength(t *testing.T) {
	input := ""
	got, err := QoiPaletteHistory(input)
	if err != nil {
		t.Fatalf("zero length: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("zero length: got %q; want %q", got, expected)
	}
}

func TestExtraBadOpcode(t *testing.T) {
	input := "80"
	got, err := QoiPaletteHistory(input)
	if err == nil {
		t.Fatalf("invalid bad opcode: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDefaultAlpha(t *testing.T) {
	input := "feff0000"
	got, err := QoiPaletteHistory(input)
	if err != nil {
		t.Fatalf("default alpha: %v", err)
	}
	const expected = "ff0000ff"
	if got != expected {
		t.Errorf("default alpha: got %q; want %q", got, expected)
	}
}
