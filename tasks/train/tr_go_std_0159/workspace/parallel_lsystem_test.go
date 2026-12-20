package parallellsystem

import (
	"testing"
)

func TestRegularEraseGeneration(t *testing.T) {
	input := "2\nAB\nA=B\nB="
	got, err := ParallelLsystem(input)
	if err != nil {
		t.Fatalf("erase generation: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("erase generation: got %q; want %q", got, expected)
	}
}

func TestRegularSimultaneous(t *testing.T) {
	input := "1\nAB\nA=B\nB=A"
	got, err := ParallelLsystem(input)
	if err != nil {
		t.Fatalf("simultaneous: %v", err)
	}
	const expected = "BA"
	if got != expected {
		t.Errorf("simultaneous: got %q; want %q", got, expected)
	}
}

func TestRegularBadDuplicate(t *testing.T) {
	input := "1\nR\nA=x\nA=y"
	got, err := ParallelLsystem(input)
	if err == nil {
		t.Fatalf("invalid bad duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
