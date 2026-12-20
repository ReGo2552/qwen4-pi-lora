package pdfpageletters

import (
	"testing"
)

func TestRegularRepeatLabels(t *testing.T) {
	input := "4\n0|A|26|p."
	got, err := PdfPageLetters(input)
	if err != nil {
		t.Fatalf("repeat labels: %v", err)
	}
	const expected = "p.Z\np.AA\np.BB\np.CC"
	if got != expected {
		t.Errorf("repeat labels: got %q; want %q", got, expected)
	}
}

func TestRegularRestart(t *testing.T) {
	input := "3\n0|D|8|v\n2|a|1|"
	got, err := PdfPageLetters(input)
	if err != nil {
		t.Fatalf("restart: %v", err)
	}
	const expected = "v8\nv9\na"
	if got != expected {
		t.Errorf("restart: got %q; want %q", got, expected)
	}
}

func TestRegularDefault(t *testing.T) {
	input := "2"
	got, err := PdfPageLetters(input)
	if err != nil {
		t.Fatalf("default: %v", err)
	}
	const expected = "1\n2"
	if got != expected {
		t.Errorf("default: got %q; want %q", got, expected)
	}
}
