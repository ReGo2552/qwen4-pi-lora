package cborbyterope

import (
	"testing"
)

func TestExtraNested(t *testing.T) {
	input := "5f5fffff"
	got, err := CborByteRope(input)
	if err == nil {
		t.Fatalf("invalid nested: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraIncomplete(t *testing.T) {
	input := "4361"
	got, err := CborByteRope(input)
	if err == nil {
		t.Fatalf("invalid incomplete: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraEmpty(t *testing.T) {
	input := "40"
	got, err := CborByteRope(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestExtraNonminimal(t *testing.T) {
	input := "580161"
	got, err := CborByteRope(input)
	if err != nil {
		t.Fatalf("nonminimal: %v", err)
	}
	const expected = "61"
	if got != expected {
		t.Errorf("nonminimal: got %q; want %q", got, expected)
	}
}
