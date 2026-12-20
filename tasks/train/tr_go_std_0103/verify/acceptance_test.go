package netenergytariffs

import (
	"testing"
)

func TestExtraFinalMinute(t *testing.T) {
	input := "RATE 0 20\nREAD 0 10\nREAD 1440 10"
	got, err := NetEnergyTariffs(input)
	if err != nil {
		t.Fatalf("final minute: %v", err)
	}
	const expected = "0"
	if got != expected {
		t.Errorf("final minute: got %q; want %q", got, expected)
	}
}

func TestExtraReversal(t *testing.T) {
	input := "RATE 0 1\nREAD 4 7\nREAD 5 5"
	got, err := NetEnergyTariffs(input)
	if err == nil {
		t.Fatalf("invalid reversal: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDuplicateNormalized(t *testing.T) {
	input := "RATE 00 1\nRATE 0 0\nREAD 1 0\nREAD 2 0"
	got, err := NetEnergyTariffs(input)
	if err == nil {
		t.Fatalf("invalid duplicate normalized: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraAllSegments(t *testing.T) {
	input := "RATE 0 5\nREAD 0 0\nREAD 30 100\nRATE 30 10\nREAD 60 300"
	got, err := NetEnergyTariffs(input)
	if err != nil {
		t.Fatalf("all segments: %v", err)
	}
	const expected = "5/2"
	if got != expected {
		t.Errorf("all segments: got %q; want %q", got, expected)
	}
}
