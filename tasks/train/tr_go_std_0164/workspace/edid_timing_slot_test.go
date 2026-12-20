package edidtimingslot

import (
	"testing"
)

func TestRegularFullHd(t *testing.T) {
	input := "023a801871382d4000000000000000000000"
	got, err := EdidTimingSlot(input)
	if err != nil {
		t.Fatalf("full hd: %v", err)
	}
	const expected = "1920x1080@60.00"
	if got != expected {
		t.Errorf("full hd: got %q; want %q", got, expected)
	}
}

func TestRegularMonitorName(t *testing.T) {
	input := "000000000000000000000000000000000000"
	got, err := EdidTimingSlot(input)
	if err == nil {
		t.Fatalf("invalid monitor name: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularShort(t *testing.T) {
	input := "01"
	got, err := EdidTimingSlot(input)
	if err == nil {
		t.Fatalf("invalid short: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
