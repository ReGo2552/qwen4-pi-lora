package fitsblankscale

import (
	"testing"
)

func TestExtraWrongPlane(t *testing.T) {
	input := "BITPIX=8\nNAXIS=2\nNAXIS1=1\nNAXIS2=1\nEND\nff"
	got, err := FitsBlankScale(input)
	if err == nil {
		t.Fatalf("invalid wrong plane: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDuplicateAxis(t *testing.T) {
	input := "BITPIX=16\nNAXIS=2\nNAXIS1=1\nNAXIS1=2\nNAXIS2=1\nEND\n0000"
	got, err := FitsBlankScale(input)
	if err == nil {
		t.Fatalf("invalid duplicate axis: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOnePixel(t *testing.T) {
	input := "BITPIX=16\nNAXIS=2\nNAXIS1=1\nNAXIS2=1\nOBJECT=sky\nBZERO=7\nEND\nfffe"
	got, err := FitsBlankScale(input)
	if err != nil {
		t.Fatalf("one pixel: %v", err)
	}
	const expected = "5:5"
	if got != expected {
		t.Errorf("one pixel: got %q; want %q", got, expected)
	}
}
