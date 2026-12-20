package prefixbooklengths

import (
	"testing"
)

func TestRegularUnevenLengths(t *testing.T) {
	input := "b 3\na 1\nc 3"
	got, err := PrefixBookLengths(input)
	if err != nil {
		t.Fatalf("uneven lengths: %v", err)
	}
	const expected = "a=0 b=100 c=101"
	if got != expected {
		t.Errorf("uneven lengths: got %q; want %q", got, expected)
	}
}

func TestRegularSortedTies(t *testing.T) {
	input := "z 2\na 2"
	got, err := PrefixBookLengths(input)
	if err != nil {
		t.Fatalf("sorted ties: %v", err)
	}
	const expected = "a=00 z=01"
	if got != expected {
		t.Errorf("sorted ties: got %q; want %q", got, expected)
	}
}

func TestRegularOversubscribed(t *testing.T) {
	input := "a 1\nb 1\nc 2"
	got, err := PrefixBookLengths(input)
	if err == nil {
		t.Fatalf("invalid oversubscribed: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
