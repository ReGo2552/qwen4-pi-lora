package curlinghammer

import (
	"testing"
)

func TestExtraOneCountingStone(t *testing.T) {
	input := "hammer R\nY:0 R:8 Y:8"
	got, err := CurlingHammer(input)
	if err != nil {
		t.Fatalf("one counting stone: %v", err)
	}
	const expected = "0:1 hammer=R"
	if got != expected {
		t.Errorf("one counting stone: got %q; want %q", got, expected)
	}
}

func TestExtraNoEnds(t *testing.T) {
	input := "hammer R"
	got, err := CurlingHammer(input)
	if err != nil {
		t.Fatalf("no ends: %v", err)
	}
	const expected = "0:0 hammer=R"
	if got != expected {
		t.Errorf("no ends: got %q; want %q", got, expected)
	}
}

func TestExtraNegative(t *testing.T) {
	input := "hammer Y\nR:-1"
	got, err := CurlingHammer(input)
	if err == nil {
		t.Fatalf("invalid negative: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOutsideHouse(t *testing.T) {
	input := "hammer Y\nR:101 Y:201"
	got, err := CurlingHammer(input)
	if err != nil {
		t.Fatalf("outside house: %v", err)
	}
	const expected = "0:0 hammer=Y"
	if got != expected {
		t.Errorf("outside house: got %q; want %q", got, expected)
	}
}
