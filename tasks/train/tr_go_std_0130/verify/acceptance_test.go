package ffpagemeter

import (
	"testing"
)

func TestExtraTwoEmptyPages(t *testing.T) {
	input := "\f\f"
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("two empty pages: %v", err)
	}
	const expected = "0,0"
	if got != expected {
		t.Errorf("two empty pages: got %q; want %q", got, expected)
	}
}

func TestExtraInitialTab(t *testing.T) {
	input := "\t"
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("initial tab: %v", err)
	}
	const expected = "8"
	if got != expected {
		t.Errorf("initial tab: got %q; want %q", got, expected)
	}
}

func TestExtraEmpty(t *testing.T) {
	input := ""
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestExtraOverstrike(t *testing.T) {
	input := "abc\b\bZ"
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("overstrike: %v", err)
	}
	const expected = "3"
	if got != expected {
		t.Errorf("overstrike: got %q; want %q", got, expected)
	}
}
