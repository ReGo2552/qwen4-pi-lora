package elfnotedirectory

import (
	"testing"
)

func TestRegularNamePadding(t *testing.T) {
	input := "LE\n02000000010000000700000041007a7a93616263"
	got, err := ElfNoteDirectory(input)
	if err != nil {
		t.Fatalf("name padding: %v", err)
	}
	const expected = "A/7=93"
	if got != expected {
		t.Errorf("name padding: got %q; want %q", got, expected)
	}
}

func TestRegularBigEndian(t *testing.T) {
	input := "BE\n00000000000000020000012c00012e2e"
	got, err := ElfNoteDirectory(input)
	if err != nil {
		t.Fatalf("big endian: %v", err)
	}
	const expected = "/300=0001"
	if got != expected {
		t.Errorf("big endian: got %q; want %q", got, expected)
	}
}

func TestRegularNoPadding(t *testing.T) {
	input := "BE\n00000000000000010000000102"
	got, err := ElfNoteDirectory(input)
	if err == nil {
		t.Fatalf("invalid no padding: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
