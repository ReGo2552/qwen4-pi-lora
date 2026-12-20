package catalogflux

import (
	"testing"
)

func TestExtraEqualZero(t *testing.T) {
	input := "0 0"
	got, err := CatalogFlux(input)
	if err != nil {
		t.Fatalf("equal zero: %v", err)
	}
	const expected = "-0.753"
	if got != expected {
		t.Errorf("equal zero: got %q; want %q", got, expected)
	}
}

func TestExtraTenComponents(t *testing.T) {
	input := "2 2 2 2 2 2 2 2 2 2"
	got, err := CatalogFlux(input)
	if err != nil {
		t.Fatalf("ten components: %v", err)
	}
	const expected = "-0.500"
	if got != expected {
		t.Errorf("ten components: got %q; want %q", got, expected)
	}
}

func TestExtraEmpty(t *testing.T) {
	input := ""
	got, err := CatalogFlux(input)
	if err == nil {
		t.Fatalf("invalid empty: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
