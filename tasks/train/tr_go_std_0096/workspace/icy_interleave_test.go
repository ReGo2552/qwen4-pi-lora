package icyinterleave

import (
	"testing"
)

func TestRegularMusicalMovements(t *testing.T) {
	input := "2\n61620253747265616d5469746c653d27493b204949273b0000000000000000000000007a"
	got, err := IcyInterleave(input)
	if err != nil {
		t.Fatalf("musical movements: %v", err)
	}
	const expected = "2=I; II"
	if got != expected {
		t.Errorf("musical movements: got %q; want %q", got, expected)
	}
}

func TestRegularZeroBlock(t *testing.T) {
	input := "1\n41004200"
	got, err := IcyInterleave(input)
	if err != nil {
		t.Fatalf("zero block: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("zero block: got %q; want %q", got, expected)
	}
}

func TestRegularMissingLength(t *testing.T) {
	input := "2\n4142"
	got, err := IcyInterleave(input)
	if err == nil {
		t.Fatalf("invalid missing length: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularBadQuote(t *testing.T) {
	input := "1\n780153747265616d5469746c653d6f6f7073"
	got, err := IcyInterleave(input)
	if err == nil {
		t.Fatalf("invalid bad quote: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
