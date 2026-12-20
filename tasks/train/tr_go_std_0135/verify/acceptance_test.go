package envdeltaorder

import (
	"testing"
)

func TestExtraUnknownDeletion(t *testing.T) {
	input := "exact|A=1|a"
	got, err := EnvDeltaOrder(input)
	if err != nil {
		t.Fatalf("unknown deletion: %v", err)
	}
	const expected = "A=1"
	if got != expected {
		t.Errorf("unknown deletion: got %q; want %q", got, expected)
	}
}

func TestExtraFoldedOverwrite(t *testing.T) {
	input := "fold|X=1,other=2|x="
	got, err := EnvDeltaOrder(input)
	if err != nil {
		t.Fatalf("folded overwrite: %v", err)
	}
	const expected = "x=,other=2"
	if got != expected {
		t.Errorf("folded overwrite: got %q; want %q", got, expected)
	}
}

func TestExtraBadBase(t *testing.T) {
	input := "exact|x|"
	got, err := EnvDeltaOrder(input)
	if err == nil {
		t.Fatalf("invalid bad base: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
