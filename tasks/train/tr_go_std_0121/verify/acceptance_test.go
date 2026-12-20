package varyaxisunion

import (
	"testing"
)

func TestExtraLaterDuplicate(t *testing.T) {
	input := "X\nY\nx"
	got, err := VaryAxisUnion(input)
	if err != nil {
		t.Fatalf("later duplicate: %v", err)
	}
	const expected = "X, Y/yes"
	if got != expected {
		t.Errorf("later duplicate: got %q; want %q", got, expected)
	}
}

func TestExtraWhitespace(t *testing.T) {
	input := " , foo ,\n  "
	got, err := VaryAxisUnion(input)
	if err != nil {
		t.Fatalf("whitespace: %v", err)
	}
	const expected = "foo/yes"
	if got != expected {
		t.Errorf("whitespace: got %q; want %q", got, expected)
	}
}

func TestExtraFirstEntry(t *testing.T) {
	input := "Accept-Encoding"
	got, err := VaryAxisUnion(input)
	if err != nil {
		t.Fatalf("first entry: %v", err)
	}
	const expected = "Accept-Encoding/yes"
	if got != expected {
		t.Errorf("first entry: got %q; want %q", got, expected)
	}
}
