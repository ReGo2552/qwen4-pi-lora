package edidtimingslot

import (
	"testing"
)

func TestExtraTinyRaster(t *testing.T) {
	input := "0100640a0032050000000000000000000000"
	got, err := EdidTimingSlot(input)
	if err != nil {
		t.Fatalf("tiny raster: %v", err)
	}
	const expected = "100x50@1.65"
	if got != expected {
		t.Errorf("tiny raster: got %q; want %q", got, expected)
	}
}

func TestExtraInterlaced(t *testing.T) {
	input := "023a801871382d4000000000000000000080"
	got, err := EdidTimingSlot(input)
	if err == nil {
		t.Fatalf("invalid interlaced: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBlankAxis(t *testing.T) {
	input := "010000010001010000000000000000000000"
	got, err := EdidTimingSlot(input)
	if err == nil {
		t.Fatalf("invalid blank axis: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
