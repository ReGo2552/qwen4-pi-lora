package lfblockrestore

import (
	"testing"
)

func TestRegularBanana(t *testing.T) {
	input := "3:2 6E,1 62,3 61"
	got, err := LfBlockRestore(input)
	if err != nil {
		t.Fatalf("banana: %v", err)
	}
	const expected = "62616e616e61"
	if got != expected {
		t.Errorf("banana: got %q; want %q", got, expected)
	}
}

func TestRegularEmpty(t *testing.T) {
	input := "0:"
	got, err := LfBlockRestore(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestRegularSameByte(t *testing.T) {
	input := "2:3 ff"
	got, err := LfBlockRestore(input)
	if err != nil {
		t.Fatalf("same byte: %v", err)
	}
	const expected = "ffffff"
	if got != expected {
		t.Errorf("same byte: got %q; want %q", got, expected)
	}
}

func TestRegularZeroRepeat(t *testing.T) {
	input := "0:0 ff"
	got, err := LfBlockRestore(input)
	if err == nil {
		t.Fatalf("invalid zero repeat: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
