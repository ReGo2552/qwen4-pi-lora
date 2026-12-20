package sgfmainline

import (
	"testing"
)

func TestRegularChosenVariation(t *testing.T) {
	input := "(;C[hi;)];B[aa](;W[])(;W[dd]))"
	got, err := SgfMainline(input)
	if err != nil {
		t.Fatalf("chosen variation: %v", err)
	}
	const expected = "B:aa W:pass"
	if got != expected {
		t.Errorf("chosen variation: got %q; want %q", got, expected)
	}
}

func TestRegularSoftBreak(t *testing.T) {
	input := "(;B[a\\\na])"
	got, err := SgfMainline(input)
	if err != nil {
		t.Fatalf("soft break: %v", err)
	}
	const expected = "B:aa"
	if got != expected {
		t.Errorf("soft break: got %q; want %q", got, expected)
	}
}

func TestRegularCommentQuote(t *testing.T) {
	input := "(;C[x\\]y];B[zz])"
	got, err := SgfMainline(input)
	if err != nil {
		t.Fatalf("comment quote: %v", err)
	}
	const expected = "B:zz"
	if got != expected {
		t.Errorf("comment quote: got %q; want %q", got, expected)
	}
}

func TestRegularTooManyMoves(t *testing.T) {
	input := "(;B[aa]W[bc])"
	got, err := SgfMainline(input)
	if err == nil {
		t.Fatalf("invalid too many moves: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
