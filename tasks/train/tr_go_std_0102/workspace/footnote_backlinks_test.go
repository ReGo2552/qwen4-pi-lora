package footnotebacklinks

import (
	"testing"
)

func TestRegularInterleaved(t *testing.T) {
	input := "B[^b]A[^a][^b]\n[^a]: alpha\n[^b]: beta"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("interleaved: %v", err)
	}
	const expected = "1 b 2 beta\n2 a 1 alpha"
	if got != expected {
		t.Errorf("interleaved: got %q; want %q", got, expected)
	}
}

func TestRegularSlashParity(t *testing.T) {
	input := "x\\[^bad] y\\\\[^a]\n[^a]: A"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("slash parity: %v", err)
	}
	const expected = "1 a 1 A"
	if got != expected {
		t.Errorf("slash parity: got %q; want %q", got, expected)
	}
}

func TestRegularUnused(t *testing.T) {
	input := "[^orphan]: one"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("unused: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("unused: got %q; want %q", got, expected)
	}
}

func TestRegularNoDefinition(t *testing.T) {
	input := "A[^x]"
	got, err := FootnoteBacklinks(input)
	if err == nil {
		t.Fatalf("invalid no definition: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularAdjacentMarkers(t *testing.T) {
	input := "[^m][^m]\n[^m]: mark"
	got, err := FootnoteBacklinks(input)
	if err != nil {
		t.Fatalf("adjacent markers: %v", err)
	}
	const expected = "1 m 2 mark"
	if got != expected {
		t.Errorf("adjacent markers: got %q; want %q", got, expected)
	}
}
