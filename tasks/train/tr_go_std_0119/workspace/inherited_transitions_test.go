package inheritedtransitions

import (
	"testing"
)

func TestRegularDeepDefault(t *testing.T) {
	input := "NODE p -\nNODE q p\nNODE r q\nINIT p q\nINIT q r\nSTART p"
	got, err := InheritedTransitions(input)
	if err != nil {
		t.Fatalf("deep default: %v", err)
	}
	const expected = "r"
	if got != expected {
		t.Errorf("deep default: got %q; want %q", got, expected)
	}
}

func TestRegularInheritedTransition(t *testing.T) {
	input := "NODE main -\nNODE view main\nNODE off -\nINIT main view\nEDGE main sleep off\nSTART main\nDO sleep"
	got, err := InheritedTransitions(input)
	if err != nil {
		t.Fatalf("inherited transition: %v", err)
	}
	const expected = "view off"
	if got != expected {
		t.Errorf("inherited transition: got %q; want %q", got, expected)
	}
}

func TestRegularIgnoredEvent(t *testing.T) {
	input := "NODE x -\nSTART x\nDO blink"
	got, err := InheritedTransitions(input)
	if err != nil {
		t.Fatalf("ignored event: %v", err)
	}
	const expected = "x x"
	if got != expected {
		t.Errorf("ignored event: got %q; want %q", got, expected)
	}
}

func TestRegularOrphan(t *testing.T) {
	input := "NODE orphan nowhere\nSTART orphan"
	got, err := InheritedTransitions(input)
	if err == nil {
		t.Fatalf("invalid orphan: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
