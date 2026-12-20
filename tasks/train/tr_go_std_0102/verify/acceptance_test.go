package footnotebacklinks

import (
	"testing"
)

func TestExtraDefinitionBodyNotScanned(t *testing.T) {
	input := "x[^t]\n[^t]: see  [^other]"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("definition body not scanned: %v", err)
	}
	const expected = "1 t 1 see  [^other]"
	if got != expected {
		t.Errorf("definition body not scanned: got %q; want %q", got, expected)
	}
}

func TestExtraDuplicates(t *testing.T) {
	input := "[^a]:\n[^a]: two"
	got, err := FootnoteBacklinks(input)
	if err == nil {
		t.Fatalf("invalid duplicates: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNonMarker(t *testing.T) {
	input := "A[ ^a ]"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("non marker: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("non marker: got %q; want %q", got, expected)
	}
}

func TestExtraForward(t *testing.T) {
	input := "[^q-1]\n[^q-1]: ok"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("forward: %v", err)
	}
	const expected = "1 q-1 1 ok"
	if got != expected {
		t.Errorf("forward: got %q; want %q", got, expected)
	}
}
