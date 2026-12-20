package copiedformularefs

import (
	"testing"
)

func TestExtraSheetEdge(t *testing.T) {
	input := "1 1\nXFD1:A1048576"
	got, err := CopiedFormulaRefs(input)
	if err != nil {
		t.Fatalf("sheet edge: %v", err)
	}
	const expected = "#REF!:#REF!"
	if got != expected {
		t.Errorf("sheet edge: got %q; want %q", got, expected)
	}
}

func TestExtraIdentifierBoundary(t *testing.T) {
	input := "1 1\nnameA1+AB4.foo+A1_2+Z9"
	got, err := CopiedFormulaRefs(input)
	if err != nil {
		t.Fatalf("identifier boundary: %v", err)
	}
	const expected = "nameA1+AB4.foo+A1_2+AA10"
	if got != expected {
		t.Errorf("identifier boundary: got %q; want %q", got, expected)
	}
}

func TestExtraInvalidHeader(t *testing.T) {
	input := "1 x\nA1"
	got, err := CopiedFormulaRefs(input)
	if err == nil {
		t.Fatalf("invalid invalid header: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOversizeHeader(t *testing.T) {
	input := "9999999 0\nA1"
	got, err := CopiedFormulaRefs(input)
	if err == nil {
		t.Fatalf("invalid oversize header: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
