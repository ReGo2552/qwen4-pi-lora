package blocktemplateclone

import (
	"testing"
)

func TestExtraReplaceCard(t *testing.T) {
	input := "{{define \"card\"}}PLAIN{{end}}"
	got, err := BlockTemplateClone(input)
	if err != nil {
		t.Fatalf("replace card: %v", err)
	}
	const expected = "PLAIN / [base M]"
	if got != expected {
		t.Errorf("replace card: got %q; want %q", got, expected)
	}
}

func TestExtraExecutionError(t *testing.T) {
	input := "{{define \"body\"}}{{.Missing}}{{end}}"
	got, err := BlockTemplateClone(input)
	if err == nil {
		t.Fatalf("invalid execution error: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNestedOverlay(t *testing.T) {
	input := "{{define \"body\"}}({{.}}){{end}}"
	got, err := BlockTemplateClone(input)
	if err != nil {
		t.Fatalf("nested overlay: %v", err)
	}
	const expected = "[(M)] / [base M]"
	if got != expected {
		t.Errorf("nested overlay: got %q; want %q", got, expected)
	}
}
