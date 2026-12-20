package shortflagcluster

import (
	"testing"
)

func TestExtraNextNegativeAsValue(t *testing.T) {
	input := "-I|-q|-v"
	got, err := ShortflagCluster(input)
	if err != nil {
		t.Fatalf("next negative as value: %v", err)
	}
	const expected = "1,false;-q;"
	if got != expected {
		t.Errorf("next negative as value: got %q; want %q", got, expected)
	}
}

func TestExtraInterspersed(t *testing.T) {
	input := "a|-v|b"
	got, err := ShortflagCluster(input)
	if err != nil {
		t.Fatalf("interspersed: %v", err)
	}
	const expected = "1,false;;a,b"
	if got != expected {
		t.Errorf("interspersed: got %q; want %q", got, expected)
	}
}

func TestExtraMissing(t *testing.T) {
	input := "-I"
	got, err := ShortflagCluster(input)
	if err == nil {
		t.Fatalf("invalid missing: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraStdinOperand(t *testing.T) {
	input := "-"
	got, err := ShortflagCluster(input)
	if err != nil {
		t.Fatalf("stdin operand: %v", err)
	}
	const expected = "0,false;;-"
	if got != expected {
		t.Errorf("stdin operand: got %q; want %q", got, expected)
	}
}
