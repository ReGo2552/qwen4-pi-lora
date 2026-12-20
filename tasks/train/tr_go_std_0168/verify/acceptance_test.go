package pdfpageletters

import (
	"testing"
)

func TestExtraNoNumericSuffix(t *testing.T) {
	input := "2\n0|none|1|draft"
	got, err := PdfPageLetters(input)
	if err != nil {
		t.Fatalf("no numeric suffix: %v", err)
	}
	const expected = "draft\ndraft"
	if got != expected {
		t.Errorf("no numeric suffix: got %q; want %q", got, expected)
	}
}

func TestExtraIndexBeyond(t *testing.T) {
	input := "1\n1|D|1|"
	got, err := PdfPageLetters(input)
	if err == nil {
		t.Fatalf("invalid index beyond: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraEmptyVolume(t *testing.T) {
	input := "0"
	got, err := PdfPageLetters(input)
	if err != nil {
		t.Fatalf("empty volume: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty volume: got %q; want %q", got, expected)
	}
}

func TestExtraLaterDuplicate(t *testing.T) {
	input := "4\n0|D|2|\n0|D|8|"
	got, err := PdfPageLetters(input)
	if err == nil {
		t.Fatalf("invalid later duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
