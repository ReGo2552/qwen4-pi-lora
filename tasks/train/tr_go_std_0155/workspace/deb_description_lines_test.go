package debdescriptionlines

import (
	"testing"
)

func TestRegularIndentIsMeaningful(t *testing.T) {
	input := "Package: p\nDescription: demo\n .\n  code\n  ."
	got, err := DebDescriptionLines(input)
	if err != nil {
		t.Fatalf("indent is meaningful: %v", err)
	}
	const expected = "demo\n\n code\n ."
	if got != expected {
		t.Errorf("indent is meaningful: got %q; want %q", got, expected)
	}
}

func TestRegularNextField(t *testing.T) {
	input := "Description: fine\nOwner: x\n y"
	got, err := DebDescriptionLines(input)
	if err != nil {
		t.Fatalf("next field: %v", err)
	}
	const expected = "fine"
	if got != expected {
		t.Errorf("next field: got %q; want %q", got, expected)
	}
}

func TestRegularMissing(t *testing.T) {
	input := "Package: p"
	got, err := DebDescriptionLines(input)
	if err == nil {
		t.Fatalf("invalid missing: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
