package sixelrepeatcursor

import (
	"testing"
)

func TestExtraAllSix(t *testing.T) {
	input := "~"
	got, err := SixelRepeatCursor(input)
	if err != nil {
		t.Fatalf("all six: %v", err)
	}
	const expected = "6@0,0..0,5"
	if got != expected {
		t.Errorf("all six: got %q; want %q", got, expected)
	}
}

func TestExtraWeakRepeat(t *testing.T) {
	input := "!0@"
	got, err := SixelRepeatCursor(input)
	if err == nil {
		t.Fatalf("invalid weak repeat: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBadRepeatTarget(t *testing.T) {
	input := "!3$"
	got, err := SixelRepeatCursor(input)
	if err == nil {
		t.Fatalf("invalid bad repeat target: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDuplicatePixel(t *testing.T) {
	input := "@$@"
	got, err := SixelRepeatCursor(input)
	if err != nil {
		t.Fatalf("duplicate pixel: %v", err)
	}
	const expected = "1@0,0..0,0"
	if got != expected {
		t.Errorf("duplicate pixel: got %q; want %q", got, expected)
	}
}
