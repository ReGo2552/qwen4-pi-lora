package debdescriptionlines

import (
	"testing"
)

func TestExtraTabContinuation(t *testing.T) {
	input := "description: ok\n\t\tcode"
	got, err := DebDescriptionLines(input)
	if err != nil {
		t.Fatalf("tab continuation: %v", err)
	}
	const expected = "ok\n\tcode"
	if got != expected {
		t.Errorf("tab continuation: got %q; want %q", got, expected)
	}
}

func TestExtraNextParagraphIgnored(t *testing.T) {
	input := "Description: first\n\nDescription: second"
	got, err := DebDescriptionLines(input)
	if err != nil {
		t.Fatalf("next paragraph ignored: %v", err)
	}
	const expected = "first"
	if got != expected {
		t.Errorf("next paragraph ignored: got %q; want %q", got, expected)
	}
}

func TestExtraDuplicate(t *testing.T) {
	input := "Description: a\nDESCRIPTION: b"
	got, err := DebDescriptionLines(input)
	if err == nil {
		t.Fatalf("invalid duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
