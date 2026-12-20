package inklinedemerits

import (
	"testing"
)

func TestRegularRaggedLast(t *testing.T) {
	input := "WIDTH 6\nWORD a 3\nWORD b 2\nWORD c 1"
	got, err := InkLineDemerits(input)
	if err != nil {
		t.Fatalf("ragged last: %v", err)
	}
	const expected = "a b\nc"
	if got != expected {
		t.Errorf("ragged last: got %q; want %q", got, expected)
	}
}

func TestRegularSeparateTexts(t *testing.T) {
	input := "WIDTH 95\nWORD A 20\nBREAK\nBREAK\nWORD B 50"
	got, err := InkLineDemerits(input)
	if err != nil {
		t.Fatalf("separate texts: %v", err)
	}
	const expected = "A\n\nB"
	if got != expected {
		t.Errorf("separate texts: got %q; want %q", got, expected)
	}
}

func TestRegularEmpty(t *testing.T) {
	input := "WIDTH 10\nBREAK"
	got, err := InkLineDemerits(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestRegularTooWide(t *testing.T) {
	input := "WIDTH 4\nWORD f 5"
	got, err := InkLineDemerits(input)
	if err == nil {
		t.Fatalf("invalid too wide: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
