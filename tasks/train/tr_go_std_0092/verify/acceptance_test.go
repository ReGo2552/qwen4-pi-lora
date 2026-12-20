package sgfmainline

import (
	"testing"
)

func TestExtraNestedChoices(t *testing.T) {
	input := "(;W[ab](;B[](;W[aa])(;W[cd]))(;B[bb]))"
	got, err := SgfMainline(input)
	if err != nil {
		t.Fatalf("nested choices: %v", err)
	}
	const expected = "W:ab B:pass W:aa"
	if got != expected {
		t.Errorf("nested choices: got %q; want %q", got, expected)
	}
}

func TestExtraUnfinishedComment(t *testing.T) {
	input := "(;C[end)"
	got, err := SgfMainline(input)
	if err == nil {
		t.Fatalf("invalid unfinished comment: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraSeparateRoots(t *testing.T) {
	input := "(;)(;)"
	got, err := SgfMainline(input)
	if err == nil {
		t.Fatalf("invalid separate roots: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNoMoves(t *testing.T) {
	input := "(;FF[4]C[text])"
	got, err := SgfMainline(input)
	if err != nil {
		t.Fatalf("no moves: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no moves: got %q; want %q", got, expected)
	}
}
