package dovetailbrackets

import (
	"testing"
)

func TestRegularTouchingScenes(t *testing.T) {
	input := "SPACE 1\nBOOK Y 4 6\nBOOK B 2 4\nLIST"
	got, err := DovetailBrackets(input)
	if err != nil {
		t.Fatalf("touching scenes: %v", err)
	}
	const expected = "B@1:2-4 Y@1:4-6"
	if got != expected {
		t.Errorf("touching scenes: got %q; want %q", got, expected)
	}
}

func TestRegularMoveNegative(t *testing.T) {
	input := "SPACE 1\nBOOK a 0 3\nMOVE a -2 1\nLIST"
	got, err := DovetailBrackets(input)
	if err != nil {
		t.Fatalf("move negative: %v", err)
	}
	const expected = "a@1:-2-1"
	if got != expected {
		t.Errorf("move negative: got %q; want %q", got, expected)
	}
}

func TestRegularRejectedMoveRetained(t *testing.T) {
	input := "SPACE 1\nBOOK a 0 3\nBOOK b 6 8\nMOVE a 7 9\nLIST"
	got, err := DovetailBrackets(input)
	if err != nil {
		t.Fatalf("rejected move retained: %v", err)
	}
	const expected = "a@1:0-3 b@1:6-8"
	if got != expected {
		t.Errorf("rejected move retained: got %q; want %q", got, expected)
	}
}

func TestRegularUnknownDrop(t *testing.T) {
	input := "SPACE 2\nDROP w"
	got, err := DovetailBrackets(input)
	if err == nil {
		t.Fatalf("invalid unknown drop: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
