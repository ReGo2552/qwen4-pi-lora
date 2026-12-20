package bracketexpander

import (
	"testing"
)

func TestExtraConstant(t *testing.T) {
	input := "tag{004..004}"
	got, err := BracketExpander(input)
	if err != nil {
		t.Fatalf("constant: %v", err)
	}
	const expected = "tag004"
	if got != expected {
		t.Errorf("constant: got %q; want %q", got, expected)
	}
}

func TestExtraTwoRanges(t *testing.T) {
	input := "{1..2}{2..3}"
	got, err := BracketExpander(input)
	if err == nil {
		t.Fatalf("invalid two ranges: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraLiteral(t *testing.T) {
	input := "note"
	got, err := BracketExpander(input)
	if err != nil {
		t.Fatalf("literal: %v", err)
	}
	const expected = "note"
	if got != expected {
		t.Errorf("literal: got %q; want %q", got, expected)
	}
}

func TestExtraAscendingPadded(t *testing.T) {
	input := "p{00..2}"
	got, err := BracketExpander(input)
	if err != nil {
		t.Fatalf("ascending padded: %v", err)
	}
	const expected = "p00 p01 p02"
	if got != expected {
		t.Errorf("ascending padded: got %q; want %q", got, expected)
	}
}
