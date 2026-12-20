package flagfilestdinguard

import (
	"testing"
)

func TestExtraOpenFailure(t *testing.T) {
	input := "- missing z"
	got, err := FlagfileStdinGuard(input)
	if err != nil {
		t.Fatalf("open failure: %v", err)
	}
	const expected = "S/+missing/true"
	if got != expected {
		t.Errorf("open failure: got %q; want %q", got, expected)
	}
}

func TestExtraEmpty(t *testing.T) {
	input := ""
	got, err := FlagfileStdinGuard(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = "//false"
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestExtraJustStdin(t *testing.T) {
	input := "-"
	got, err := FlagfileStdinGuard(input)
	if err != nil {
		t.Fatalf("just stdin: %v", err)
	}
	const expected = "S//false"
	if got != expected {
		t.Errorf("just stdin: got %q; want %q", got, expected)
	}
}
