package intltextchunk

import (
	"testing"
)

func TestSpecPlain(t *testing.T) {
	input := "5469746c65000000667200546974726500c3a974c3a9"
	got, err := IntlTextChunk(input)
	if err != nil {
		t.Fatalf("plain: valid input rejected: %v", err)
	}
	want := "[\"Title\",\"fr\",\"Titre\",\"été\"]"
	if got != want {
		t.Errorf("plain mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCompressed(t *testing.T) {
	input := "436f6d6d656e740001006465004e616d6500789cf348ccc9c90700057c01f1"
	got, err := IntlTextChunk(input)
	if err != nil {
		t.Fatalf("compressed: valid input rejected: %v", err)
	}
	want := "[\"Comment\",\"de\",\"Name\",\"Hallo\"]"
	if got != want {
		t.Errorf("compressed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBlanks(t *testing.T) {
	input := "43617074696f6e0000000000"
	got, err := IntlTextChunk(input)
	if err != nil {
		t.Fatalf("blanks: valid input rejected: %v", err)
	}
	want := "[\"Caption\",\"\",\"\",\"\"]"
	if got != want {
		t.Errorf("blanks mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissingDelimiter(t *testing.T) {
	input := "666f6f"
	got, err := IntlTextChunk(input)
	if err == nil {
		t.Fatalf("missing delimiter: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
