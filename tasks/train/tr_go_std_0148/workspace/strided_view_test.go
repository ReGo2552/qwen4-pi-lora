package stridedview

import (
	"testing"
)

func TestRegularReverseColumns(t *testing.T) {
	input := "2 2 3 3 -1\na b c d e f"
	got, err := StridedView(input)
	if err != nil {
		t.Fatalf("reverse columns: %v", err)
	}
	const expected = "c b a\nf e d"
	if got != expected {
		t.Errorf("reverse columns: got %q; want %q", got, expected)
	}
}

func TestRegularBroadcast(t *testing.T) {
	input := "1 3 2 0 0\na b"
	got, err := StridedView(input)
	if err != nil {
		t.Fatalf("broadcast: %v", err)
	}
	const expected = "b b\nb b\nb b"
	if got != expected {
		t.Errorf("broadcast: got %q; want %q", got, expected)
	}
}

func TestRegularNoCells(t *testing.T) {
	input := "99 4 0 1 1\n"
	got, err := StridedView(input)
	if err != nil {
		t.Fatalf("no cells: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no cells: got %q; want %q", got, expected)
	}
}
