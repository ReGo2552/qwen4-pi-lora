package byoyomiperiods

import (
	"testing"
)

func TestRegularExactDeadline(t *testing.T) {
	input := "CLOCK 0 10 3\nTURN B 10\nTURN B 20"
	got, err := ByoyomiPeriods(input)
	if err != nil {
		t.Fatalf("exact deadline: %v", err)
	}
	const expected = "B:0/2 W:0/3"
	if got != expected {
		t.Errorf("exact deadline: got %q; want %q", got, expected)
	}
}

func TestRegularMainCrossover(t *testing.T) {
	input := "CLOCK 5 10 2\nTURN B 15\nTURN W 4"
	got, err := ByoyomiPeriods(input)
	if err != nil {
		t.Fatalf("main crossover: %v", err)
	}
	const expected = "B:0/2 W:1/2"
	if got != expected {
		t.Errorf("main crossover: got %q; want %q", got, expected)
	}
}

func TestRegularFlag(t *testing.T) {
	input := "CLOCK 3 5 2\nTURN W 14"
	got, err := ByoyomiPeriods(input)
	if err != nil {
		t.Fatalf("flag: %v", err)
	}
	const expected = "B:3/2 W:flag"
	if got != expected {
		t.Errorf("flag: got %q; want %q", got, expected)
	}
}

func TestRegularLateSecondMove(t *testing.T) {
	input := "CLOCK 0 1 1\nTURN B 2\nTURN B 0"
	got, err := ByoyomiPeriods(input)
	if err == nil {
		t.Fatalf("invalid late second move: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
