package fatextentwalk

import (
	"testing"
)

func TestExtraLongChain(t *testing.T) {
	input := "2 1\n00000003f0ff\naa\nbb"
	got, err := Fat12ExtentWalk(input)
	if err == nil {
		t.Fatalf("invalid long chain: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraExactBoundary(t *testing.T) {
	input := "2 2\n000000f80f\n0102"
	got, err := Fat12ExtentWalk(input)
	if err != nil {
		t.Fatalf("exact boundary: %v", err)
	}
	const expected = "0102"
	if got != expected {
		t.Errorf("exact boundary: got %q; want %q", got, expected)
	}
}

func TestExtraFileTooLarge(t *testing.T) {
	input := "2 3\n000000ff0f\nabab"
	got, err := Fat12ExtentWalk(input)
	if err == nil {
		t.Fatalf("invalid file too large: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraHighFirst(t *testing.T) {
	input := "9 1\n000000f80f\n01"
	got, err := Fat12ExtentWalk(input)
	if err == nil {
		t.Fatalf("invalid high first: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
