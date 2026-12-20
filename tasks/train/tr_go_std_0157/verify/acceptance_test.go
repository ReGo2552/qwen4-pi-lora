package bitpackedgroups

import (
	"testing"
)

func TestExtraTwoBitRamp(t *testing.T) {
	input := "2\ne4e4"
	got, err := BitpackedGroups(input)
	if err != nil {
		t.Fatalf("two bit ramp: %v", err)
	}
	const expected = "0,1,2,3,0,1,2,3"
	if got != expected {
		t.Errorf("two bit ramp: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyBits(t *testing.T) {
	input := "12\n"
	got, err := BitpackedGroups(input)
	if err != nil {
		t.Fatalf("empty bits: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty bits: got %q; want %q", got, expected)
	}
}

func TestExtraWidthZero(t *testing.T) {
	input := "0\n00"
	got, err := BitpackedGroups(input)
	if err == nil {
		t.Fatalf("invalid width zero: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
