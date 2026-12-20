package decodeddrainreader

import (
	"testing"
)

func TestExtraZero(t *testing.T) {
	input := "0|ok|abc"
	got, err := DecodedDrainReader(input)
	if err != nil {
		t.Fatalf("zero: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("zero: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyInput(t *testing.T) {
	input := "2|ok|"
	got, err := DecodedDrainReader(input)
	if err != nil {
		t.Fatalf("empty input: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty input: got %q; want %q", got, expected)
	}
}

func TestExtraManyTurns(t *testing.T) {
	input := "4|ok|abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghij"
	got, err := DecodedDrainReader(input)
	if err != nil {
		t.Fatalf("many turns: %v", err)
	}
	const expected = "ghij"
	if got != expected {
		t.Errorf("many turns: got %q; want %q", got, expected)
	}
}

func TestExtraNegative(t *testing.T) {
	input := "-1|ok|a"
	got, err := DecodedDrainReader(input)
	if err == nil {
		t.Fatalf("invalid negative: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
