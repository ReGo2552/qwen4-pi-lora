package cborbyterope

import (
	"testing"
)

func TestRegularIndefinite(t *testing.T) {
	input := "5f426162404163ff"
	got, err := CborByteRope(input)
	if err != nil {
		t.Fatalf("indefinite: %v", err)
	}
	const expected = "616263"
	if got != expected {
		t.Errorf("indefinite: got %q; want %q", got, expected)
	}
}

func TestRegularTailAfterBreak(t *testing.T) {
	input := "5fff00"
	got, err := CborByteRope(input)
	if err == nil {
		t.Fatalf("invalid tail after break: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularLongForm(t *testing.T) {
	input := "5900020001"
	got, err := CborByteRope(input)
	if err != nil {
		t.Fatalf("long form: %v", err)
	}
	const expected = "0001"
	if got != expected {
		t.Errorf("long form: got %q; want %q", got, expected)
	}
}
