package dovetailbrackets

import (
	"testing"
)

func TestExtraStickToCurrent(t *testing.T) {
	input := "SPACE 2\nBOOK a 1 5\nBOOK b 1 5\nDROP a\nMOVE b 7 9\nLIST"
	got, err := DovetailBrackets(input)
	if err != nil {
		t.Fatalf("stick to current: %v", err)
	}
	const expected = "b@2:7-9"
	if got != expected {
		t.Errorf("stick to current: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyList(t *testing.T) {
	input := "SPACE 1\nLIST"
	got, err := DovetailBrackets(input)
	if err != nil {
		t.Fatalf("empty list: %v", err)
	}
	const expected = "-"
	if got != expected {
		t.Errorf("empty list: got %q; want %q", got, expected)
	}
}

func TestExtraDuplicate(t *testing.T) {
	input := "SPACE 1\nBOOK a 1 2\nBOOK a 9 10"
	got, err := DovetailBrackets(input)
	if err == nil {
		t.Fatalf("invalid duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraReversedWindow(t *testing.T) {
	input := "SPACE 2\nBOOK a 3 2"
	got, err := DovetailBrackets(input)
	if err == nil {
		t.Fatalf("invalid reversed window: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
