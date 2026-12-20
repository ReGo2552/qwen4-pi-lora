package byoyomiperiods

import (
	"testing"
)

func TestExtraFreshPeriodsEachTurn(t *testing.T) {
	input := "CLOCK 0 10 2\nTURN W 9\nTURN W 9"
	got, err := ByoyomiPeriods(input)
	if err != nil {
		t.Fatalf("fresh periods each turn: %v", err)
	}
	const expected = "B:0/2 W:0/2"
	if got != expected {
		t.Errorf("fresh periods each turn: got %q; want %q", got, expected)
	}
}

func TestExtraEmptySetup(t *testing.T) {
	input := "CLOCK 4 9 1"
	got, err := ByoyomiPeriods(input)
	if err != nil {
		t.Fatalf("empty setup: %v", err)
	}
	const expected = "B:4/1 W:4/1"
	if got != expected {
		t.Errorf("empty setup: got %q; want %q", got, expected)
	}
}

func TestExtraZeroPeriod(t *testing.T) {
	input := "CLOCK 6 0 1"
	got, err := ByoyomiPeriods(input)
	if err == nil {
		t.Fatalf("invalid zero period: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraMoreSetup(t *testing.T) {
	input := "CLOCK 0 10 2\nCLOCK 0 10 2"
	got, err := ByoyomiPeriods(input)
	if err == nil {
		t.Fatalf("invalid more setup: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
