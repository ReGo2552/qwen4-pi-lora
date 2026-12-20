package fitsblankscale

import (
	"testing"
)

func TestRegularNegativeRawSentinel(t *testing.T) {
	input := "BITPIX=16\nNAXIS=2\nNAXIS1=2\nNAXIS2=2\nBLANK=-1\nBSCALE=-2\nBZERO=10\nEND\nffff0002fffd0004"
	got, err := FitsBlankScale(input)
	if err != nil {
		t.Fatalf("negative raw sentinel: %v", err)
	}
	const expected = "6:6\n2:16"
	if got != expected {
		t.Errorf("negative raw sentinel: got %q; want %q", got, expected)
	}
}

func TestRegularBlankRow(t *testing.T) {
	input := "BITPIX=16\nNAXIS=2\nNAXIS1=2\nNAXIS2=2\nBLANK=0\nEND\n0000000000010002"
	got, err := FitsBlankScale(input)
	if err != nil {
		t.Fatalf("blank row: %v", err)
	}
	const expected = "blank\n1:2"
	if got != expected {
		t.Errorf("blank row: got %q; want %q", got, expected)
	}
}

func TestRegularSignedExtrema(t *testing.T) {
	input := "BITPIX=16\nNAXIS=2\nNAXIS1=2\nNAXIS2=2\nEND\n80007fff00000001"
	got, err := FitsBlankScale(input)
	if err != nil {
		t.Fatalf("signed extrema: %v", err)
	}
	const expected = "-32768:32767\n0:1"
	if got != expected {
		t.Errorf("signed extrema: got %q; want %q", got, expected)
	}
}

func TestRegularShortSlab(t *testing.T) {
	input := "BITPIX=16\nNAXIS=2\nNAXIS1=2\nNAXIS2=2\nEND\n0000"
	got, err := FitsBlankScale(input)
	if err == nil {
		t.Fatalf("invalid short slab: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
