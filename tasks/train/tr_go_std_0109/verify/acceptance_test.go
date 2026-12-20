package corpsseatmatch

import (
	"testing"
)

func TestExtraChain(t *testing.T) {
	input := "PART a\nPART b\nPART c\nCAN X a\nCAN Y a\nCAN Y b\nCAN Z b\nCAN X c"
	got, err := CorpsSeatMatch(input)
	if err != nil {
		t.Fatalf("chain: %v", err)
	}
	const expected = "a=Y b=Z c=X"
	if got != expected {
		t.Errorf("chain: got %q; want %q", got, expected)
	}
}

func TestExtraUnknown(t *testing.T) {
	input := "CAN Y a"
	got, err := CorpsSeatMatch(input)
	if err == nil {
		t.Fatalf("invalid unknown: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDuplicateEdge(t *testing.T) {
	input := "PART a\nCAN Z a\nCAN Z a"
	got, err := CorpsSeatMatch(input)
	if err != nil {
		t.Fatalf("duplicate edge: %v", err)
	}
	const expected = "a=Z"
	if got != expected {
		t.Errorf("duplicate edge: got %q; want %q", got, expected)
	}
}

func TestExtraDuplicateRoles(t *testing.T) {
	input := "PART a\nPART a"
	got, err := CorpsSeatMatch(input)
	if err == nil {
		t.Fatalf("invalid duplicate roles: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
