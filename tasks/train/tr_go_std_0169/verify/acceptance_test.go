package mboxrdbodyunquote

import (
	"testing"
)

func TestExtraThreeLevels(t *testing.T) {
	input := ">>>From x\r\n"
	got, err := MboxrdBodyUnquote(input)
	if err != nil {
		t.Fatalf("three levels: %v", err)
	}
	const expected = ">>From x\r\n"
	if got != expected {
		t.Errorf("three levels: got %q; want %q", got, expected)
	}
}

func TestExtraTabsDiffer(t *testing.T) {
	input := ">From\tn"
	got, err := MboxrdBodyUnquote(input)
	if err != nil {
		t.Fatalf("tabs differ: %v", err)
	}
	const expected = ">From\tn"
	if got != expected {
		t.Errorf("tabs differ: got %q; want %q", got, expected)
	}
}

func TestExtraNoBytes(t *testing.T) {
	input := ""
	got, err := MboxrdBodyUnquote(input)
	if err != nil {
		t.Fatalf("no bytes: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no bytes: got %q; want %q", got, expected)
	}
}
