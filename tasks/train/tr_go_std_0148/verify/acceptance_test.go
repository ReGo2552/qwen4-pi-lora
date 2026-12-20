package stridedview

import (
	"testing"
)

func TestExtraColumnMajor(t *testing.T) {
	input := "0 2 3 1 2\n0 1 2 3 4 5"
	got, err := StridedView(input)
	if err != nil {
		t.Fatalf("column major: %v", err)
	}
	const expected = "0 2 4\n1 3 5"
	if got != expected {
		t.Errorf("column major: got %q; want %q", got, expected)
	}
}

func TestExtraPastEnd(t *testing.T) {
	input := "0 2 2 4 1\nx y z"
	got, err := StridedView(input)
	if err == nil {
		t.Fatalf("invalid past end: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNegativeAddress(t *testing.T) {
	input := "0 1 2 0 -1\na b"
	got, err := StridedView(input)
	if err == nil {
		t.Fatalf("invalid negative address: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
