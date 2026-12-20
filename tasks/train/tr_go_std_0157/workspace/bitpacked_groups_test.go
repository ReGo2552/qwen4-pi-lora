package bitpackedgroups

import (
	"testing"
)

func TestRegularWidthOne(t *testing.T) {
	input := "1\n81"
	got, err := BitpackedGroups(input)
	if err != nil {
		t.Fatalf("width one: %v", err)
	}
	const expected = "1,0,0,0,0,0,0,1"
	if got != expected {
		t.Errorf("width one: got %q; want %q", got, expected)
	}
}

func TestRegularThreeBitRamp(t *testing.T) {
	input := "3\n88c6fa"
	got, err := BitpackedGroups(input)
	if err != nil {
		t.Fatalf("three bit ramp: %v", err)
	}
	const expected = "0,1,2,3,4,5,6,7"
	if got != expected {
		t.Errorf("three bit ramp: got %q; want %q", got, expected)
	}
}

func TestRegularPartialGroup(t *testing.T) {
	input := "3\nc0"
	got, err := BitpackedGroups(input)
	if err == nil {
		t.Fatalf("invalid partial group: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
