package fatextentwalk

import (
	"testing"
)

func TestRegularFragmented(t *testing.T) {
	input := "3 3\n000000ff2f00\naabb\nccdd"
	got, err := Fat12ExtentWalk(input)
	if err != nil {
		t.Fatalf("fragmented: %v", err)
	}
	const expected = "ccddaa"
	if got != expected {
		t.Errorf("fragmented: got %q; want %q", got, expected)
	}
}

func TestRegularBadMarker(t *testing.T) {
	input := "2 2\n000000f70f\nabcd"
	got, err := Fat12ExtentWalk(input)
	if err == nil {
		t.Fatalf("invalid bad marker: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularEmptyFile(t *testing.T) {
	input := "0 0\n0000000000\n00"
	got, err := Fat12ExtentWalk(input)
	if err != nil {
		t.Fatalf("empty file: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty file: got %q; want %q", got, expected)
	}
}

func TestRegularChainCycles(t *testing.T) {
	input := "2 2\n00000002f0ff\n01\n02"
	got, err := Fat12ExtentWalk(input)
	if err == nil {
		t.Fatalf("invalid chain cycles: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
