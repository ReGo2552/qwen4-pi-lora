package qoipalettehistory

import (
	"testing"
)

func TestRegularAlphaSurvivesRgb(t *testing.T) {
	input := "ff0102030afe090807"
	got, err := QoiPaletteHistory(input)
	if err != nil {
		t.Fatalf("alpha survives rgb: %v", err)
	}
	const expected = "0102030a 0908070a"
	if got != expected {
		t.Errorf("alpha survives rgb: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyIndex(t *testing.T) {
	input := "02"
	got, err := QoiPaletteHistory(input)
	if err != nil {
		t.Fatalf("empty index: %v", err)
	}
	const expected = "00000000"
	if got != expected {
		t.Errorf("empty index: got %q; want %q", got, expected)
	}
}

func TestRegularShortRgba(t *testing.T) {
	input := "ffffff"
	got, err := QoiPaletteHistory(input)
	if err == nil {
		t.Fatalf("invalid short rgba: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
