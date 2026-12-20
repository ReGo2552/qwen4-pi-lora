package prefixbooklengths

import (
	"testing"
)

func TestExtraEmpty(t *testing.T) {
	input := ""
	got, err := PrefixBookLengths(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestExtraIncomplete(t *testing.T) {
	input := "only 5"
	got, err := PrefixBookLengths(input)
	if err != nil {
		t.Fatalf("incomplete: %v", err)
	}
	const expected = "only=00000"
	if got != expected {
		t.Errorf("incomplete: got %q; want %q", got, expected)
	}
}

func TestExtraDuplicate(t *testing.T) {
	input := "a 2\na 3"
	got, err := PrefixBookLengths(input)
	if err == nil {
		t.Fatalf("invalid duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
