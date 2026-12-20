package inheritedtransitions

import (
	"testing"
)

func TestExtraLeafOverrides(t *testing.T) {
	input := "NODE a -\nNODE b a\nNODE c -\nINIT a b\nEDGE a go c\nEDGE b go b\nSTART a\nDO go"
	got, err := InheritedTransitions(input)
	if err != nil {
		t.Fatalf("leaf overrides: %v", err)
	}
	const expected = "b b"
	if got != expected {
		t.Errorf("leaf overrides: got %q; want %q", got, expected)
	}
}

func TestExtraBadDefault(t *testing.T) {
	input := "NODE r -\nNODE x -\nINIT r x\nSTART r"
	got, err := InheritedTransitions(input)
	if err == nil {
		t.Fatalf("invalid bad default: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDuplicateEdge(t *testing.T) {
	input := "NODE r -\nEDGE r e r\nEDGE r e r\nSTART r"
	got, err := InheritedTransitions(input)
	if err == nil {
		t.Fatalf("invalid duplicate edge: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraFrozen(t *testing.T) {
	input := "NODE r -\nSTART r\nNODE x r"
	got, err := InheritedTransitions(input)
	if err == nil {
		t.Fatalf("invalid frozen: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
