package bracketexpander

import (
	"strings"
	"testing"
)

func BracketExpander(raw string) (string, error) {

	vals, e := ExpandLabels(raw)
	return strings.Join(vals, " "), e

}
func TestRegularRightPaddedEnd(t *testing.T) {
	input := "p{3..01}x"
	got, err := BracketExpander(input)
	if err != nil {
		t.Fatalf("right padded end: %v", err)
	}
	const expected = "p03x p02x p01x"
	if got != expected {
		t.Errorf("right padded end: got %q; want %q", got, expected)
	}
}

func TestRegularNoPadding(t *testing.T) {
	input := "A{8..10}"
	got, err := BracketExpander(input)
	if err != nil {
		t.Fatalf("no padding: %v", err)
	}
	const expected = "A8 A9 A10"
	if got != expected {
		t.Errorf("no padding: got %q; want %q", got, expected)
	}
}

func TestRegularMissingEnd(t *testing.T) {
	input := "p{2..}"
	got, err := BracketExpander(input)
	if err == nil {
		t.Fatalf("invalid missing end: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
