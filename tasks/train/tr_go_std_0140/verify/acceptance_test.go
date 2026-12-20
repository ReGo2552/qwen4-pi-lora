package suffixhitmap

import (
	"testing"
)

func TestExtraEndRune(t *testing.T) {
	input := "ø\nøéø"
	got, err := SuffixHitmap(input)
	if err != nil {
		t.Fatalf("end rune: %v", err)
	}
	const expected = "0,2"
	if got != expected {
		t.Errorf("end rune: got %q; want %q", got, expected)
	}
}

func TestExtraNoMatch(t *testing.T) {
	input := "ink\npaper"
	got, err := SuffixHitmap(input)
	if err != nil {
		t.Fatalf("no match: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no match: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyDocument(t *testing.T) {
	input := "hi\n"
	got, err := SuffixHitmap(input)
	if err != nil {
		t.Fatalf("empty document: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty document: got %q; want %q", got, expected)
	}
}
