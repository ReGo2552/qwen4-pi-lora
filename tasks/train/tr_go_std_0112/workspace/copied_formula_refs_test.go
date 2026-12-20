package copiedformularefs

import (
	"testing"
)

func TestRegularMixedAnchors(t *testing.T) {
	input := "2 -1\n=A3+$A3+A$3+$A$3"
	got, err := CopiedFormulaRefs(input)
	if err != nil {
		t.Fatalf("mixed anchors: %v", err)
	}
	const expected = "=C2+$A2+C$3+$A$3"
	if got != expected {
		t.Errorf("mixed anchors: got %q; want %q", got, expected)
	}
}

func TestRegularQuoted(t *testing.T) {
	input := "1 1\n=\"A1\"\"B2\"&A1"
	got, err := CopiedFormulaRefs(input)
	if err != nil {
		t.Fatalf("quoted: %v", err)
	}
	const expected = "=\"A1\"\"B2\"&B2"
	if got != expected {
		t.Errorf("quoted: got %q; want %q", got, expected)
	}
}

func TestRegularEdge(t *testing.T) {
	input := "-1 0\nA4:B4"
	got, err := CopiedFormulaRefs(input)
	if err != nil {
		t.Fatalf("edge: %v", err)
	}
	const expected = "#REF!:A4"
	if got != expected {
		t.Errorf("edge: got %q; want %q", got, expected)
	}
}

func TestRegularUnclosed(t *testing.T) {
	input := "0 0\n\"A2"
	got, err := CopiedFormulaRefs(input)
	if err == nil {
		t.Fatalf("invalid unclosed: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
