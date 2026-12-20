package vcardnameparts

import (
	"testing"
)

func TestExtraQuoteSemicolon(t *testing.T) {
	input := "A\\;B;;;;"
	got, err := VcardNameParts(input)
	if err != nil {
		t.Fatalf("quote semicolon: %v", err)
	}
	const expected = "[[\"A;B\"],[\"\"],[\"\"],[\"\"],[\"\"]]"
	if got != expected {
		t.Errorf("quote semicolon: got %q; want %q", got, expected)
	}
}

func TestExtraUnrecognized(t *testing.T) {
	input := "A\\q;;;;"
	got, err := VcardNameParts(input)
	if err == nil {
		t.Fatalf("invalid unrecognized: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraEmptyListElement(t *testing.T) {
	input := ",;;;;"
	got, err := VcardNameParts(input)
	if err != nil {
		t.Fatalf("empty list element: %v", err)
	}
	const expected = "[[\"\",\"\"],[\"\"],[\"\"],[\"\"],[\"\"]]"
	if got != expected {
		t.Errorf("empty list element: got %q; want %q", got, expected)
	}
}
