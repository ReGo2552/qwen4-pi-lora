package catalogflux

import (
	"testing"
)

func TestRegularDimBinary(t *testing.T) {
	input := "9000 9000"
	got, err := CatalogFlux(input)
	if err != nil {
		t.Fatalf("dim binary: %v", err)
	}
	const expected = "8999.247"
	if got != expected {
		t.Errorf("dim binary: got %q; want %q", got, expected)
	}
}

func TestRegularSingleBright(t *testing.T) {
	input := "-9200"
	got, err := CatalogFlux(input)
	if err != nil {
		t.Fatalf("single bright: %v", err)
	}
	const expected = "-9200.000"
	if got != expected {
		t.Errorf("single bright: got %q; want %q", got, expected)
	}
}

func TestRegularBadCatalog(t *testing.T) {
	input := "4 NaN"
	got, err := CatalogFlux(input)
	if err == nil {
		t.Fatalf("invalid bad catalog: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
