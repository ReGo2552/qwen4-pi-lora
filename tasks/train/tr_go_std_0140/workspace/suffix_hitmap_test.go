package suffixhitmap

import (
	"testing"
)

func TestRegularUnicodePrefix(t *testing.T) {
	input := "ab\nжabжab"
	got, err := SuffixHitmap(input)
	if err != nil {
		t.Fatalf("Unicode prefix: %v", err)
	}
	const expected = "1,4"
	if got != expected {
		t.Errorf("Unicode prefix: got %q; want %q", got, expected)
	}
}

func TestRegularOverlapping(t *testing.T) {
	input := "aa\naaaa"
	got, err := SuffixHitmap(input)
	if err != nil {
		t.Fatalf("overlapping: %v", err)
	}
	const expected = "0,1,2"
	if got != expected {
		t.Errorf("overlapping: got %q; want %q", got, expected)
	}
}

func TestRegularNoPhrase(t *testing.T) {
	input := "\nab"
	got, err := SuffixHitmap(input)
	if err == nil {
		t.Fatalf("invalid no phrase: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
