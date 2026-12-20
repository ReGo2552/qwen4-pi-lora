package lfblockrestore

import (
	"testing"
)

func TestExtraMixedOccurrences(t *testing.T) {
	input := "1:1 62,1 61"
	got, err := LfBlockRestore(input)
	if err != nil {
		t.Fatalf("mixed occurrences: %v", err)
	}
	const expected = "6261"
	if got != expected {
		t.Errorf("mixed occurrences: got %q; want %q", got, expected)
	}
}

func TestExtraPrimaryAtEnd(t *testing.T) {
	input := "1:1 41"
	got, err := LfBlockRestore(input)
	if err == nil {
		t.Fatalf("invalid primary at end: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraExcessiveExpansion(t *testing.T) {
	input := "0:16385 00"
	got, err := LfBlockRestore(input)
	if err == nil {
		t.Fatalf("invalid excessive expansion: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraFullAlphabetEdge(t *testing.T) {
	input := "0:1 ff"
	got, err := LfBlockRestore(input)
	if err != nil {
		t.Fatalf("full alphabet edge: %v", err)
	}
	const expected = "ff"
	if got != expected {
		t.Errorf("full alphabet edge: got %q; want %q", got, expected)
	}
}
