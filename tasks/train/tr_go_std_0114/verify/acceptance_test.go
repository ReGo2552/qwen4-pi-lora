package ladderstaircase

import (
	"testing"
)

func TestExtraFlatGame(t *testing.T) {
	input := "SET 2 2 2 1\nSCORE ok\nSCORE ok\nSCORE miss\nASK"
	got, err := LadderStaircase(input)
	if err != nil {
		t.Fatalf("flat game: %v", err)
	}
	const expected = "2/1/0"
	if got != expected {
		t.Errorf("flat game: got %q; want %q", got, expected)
	}
}

func TestExtraMissingSetup(t *testing.T) {
	input := "SCORE ok"
	got, err := LadderStaircase(input)
	if err == nil {
		t.Fatalf("invalid missing setup: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraExplicitAsks(t *testing.T) {
	input := "SET 0 5 1 3\nASK\nASK"
	got, err := LadderStaircase(input)
	if err != nil {
		t.Fatalf("explicit asks: %v", err)
	}
	const expected = "1/3/0\n1/3/0"
	if got != expected {
		t.Errorf("explicit asks: got %q; want %q", got, expected)
	}
}

func TestExtraReinitialization(t *testing.T) {
	input := "SET 1 4 1 1\nSET 1 4 2 1"
	got, err := LadderStaircase(input)
	if err == nil {
		t.Fatalf("invalid reinitialization: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
