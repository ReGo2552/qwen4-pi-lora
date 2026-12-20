package ladderstaircase

import (
	"testing"
)

func TestRegularBlockedDirectionNotReal(t *testing.T) {
	input := "SET 0 4 0 2\nSCORE miss\nSCORE ok\nSCORE ok\nASK"
	got, err := LadderStaircase(input)
	if err != nil {
		t.Fatalf("blocked direction not real: %v", err)
	}
	const expected = "2/2/0"
	if got != expected {
		t.Errorf("blocked direction not real: got %q; want %q", got, expected)
	}
}

func TestRegularTwoReversals(t *testing.T) {
	input := "SET -10 10 0 4\nSCORE ok\nSCORE ok\nSCORE miss\nSCORE ok\nSCORE ok\nASK"
	got, err := LadderStaircase(input)
	if err != nil {
		t.Fatalf("two reversals: %v", err)
	}
	const expected = "4/2/2"
	if got != expected {
		t.Errorf("two reversals: got %q; want %q", got, expected)
	}
}

func TestRegularMissResetsStreak(t *testing.T) {
	input := "SET 0 4 3 1\nSCORE ok\nSCORE miss\nSCORE ok\nASK"
	got, err := LadderStaircase(input)
	if err != nil {
		t.Fatalf("miss resets streak: %v", err)
	}
	const expected = "2/1/0"
	if got != expected {
		t.Errorf("miss resets streak: got %q; want %q", got, expected)
	}
}

func TestRegularInvalidLimits(t *testing.T) {
	input := "SET 5 0 2 1"
	got, err := LadderStaircase(input)
	if err == nil {
		t.Fatalf("invalid invalid limits: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
