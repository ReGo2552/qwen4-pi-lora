package paxrecordcursor

import (
	"testing"
)

func TestRegularOverride(t *testing.T) {
	input := "11 x=first\n8 x=two\n"
	got, err := PaxRecordCursor(input)
	if err != nil {
		t.Fatalf("override: %v", err)
	}
	const expected = "x=\"two\""
	if got != expected {
		t.Errorf("override: got %q; want %q", got, expected)
	}
}

func TestRegularEmbeddedNewline(t *testing.T) {
	input := "8 z=a\nb\n7 a=é\n"
	got, err := PaxRecordCursor(input)
	if err != nil {
		t.Fatalf("embedded newline: %v", err)
	}
	const expected = "a=\"é\"\nz=\"a\\nb\""
	if got != expected {
		t.Errorf("embedded newline: got %q; want %q", got, expected)
	}
}

func TestRegularTruncated(t *testing.T) {
	input := "14 name=abc\n"
	got, err := PaxRecordCursor(input)
	if err == nil {
		t.Fatalf("invalid truncated: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
