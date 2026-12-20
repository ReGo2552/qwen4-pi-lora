package netenergytariffs

import (
	"testing"
)

func TestRegularOutOfOrder(t *testing.T) {
	input := "RATE 0 25\nREAD 120 1000\nREAD 0 0"
	got, err := NetEnergyTariffs(input)
	if err != nil {
		t.Fatalf("out of order: %v", err)
	}
	const expected = "25"
	if got != expected {
		t.Errorf("out of order: got %q; want %q", got, expected)
	}
}

func TestRegularThreePrices(t *testing.T) {
	input := "RATE 0 10\nRATE 10 30\nRATE 90 60\nREAD 20 100\nREAD 40 400"
	got, err := NetEnergyTariffs(input)
	if err != nil {
		t.Fatalf("three prices: %v", err)
	}
	const expected = "9"
	if got != expected {
		t.Errorf("three prices: got %q; want %q", got, expected)
	}
}

func TestRegularSplitFraction(t *testing.T) {
	input := "READ 1 0\nREAD 4 100\nRATE 0 10\nRATE 2 20"
	got, err := NetEnergyTariffs(input)
	if err != nil {
		t.Fatalf("split fraction: %v", err)
	}
	const expected = "5/3"
	if got != expected {
		t.Errorf("split fraction: got %q; want %q", got, expected)
	}
}

func TestRegularMissingRateZero(t *testing.T) {
	input := "READ 1 5\nREAD 2 4\nRATE 1 1"
	got, err := NetEnergyTariffs(input)
	if err == nil {
		t.Fatalf("invalid missing rate zero: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
