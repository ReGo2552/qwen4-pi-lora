package elfnotedirectory

import (
	"testing"
)

func TestExtraNoRecords(t *testing.T) {
	input := "LE\n"
	got, err := ElfNoteDirectory(input)
	if err != nil {
		t.Fatalf("no records: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no records: got %q; want %q", got, expected)
	}
}

func TestExtraBadNameEnding(t *testing.T) {
	input := "LE\n03000000000000000100000058595a2e"
	got, err := ElfNoteDirectory(input)
	if err == nil {
		t.Fatalf("invalid bad name ending: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraLengthOverflow(t *testing.T) {
	input := "LE\nffffffff0000000001000000"
	got, err := ElfNoteDirectory(input)
	if err == nil {
		t.Fatalf("invalid length overflow: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
