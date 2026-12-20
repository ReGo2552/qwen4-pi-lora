package flacseekanchor

import (
	"testing"
)

func TestRegularAtMarker(t *testing.T) {
	input := "40\n000000000000000a00000000000000370020000000000000002800000000000000780012"
	got, err := FlacSeekAnchor(input)
	if err != nil {
		t.Fatalf("at marker: %v", err)
	}
	const expected = "40@120+18"
	if got != expected {
		t.Errorf("at marker: got %q; want %q", got, expected)
	}
}

func TestRegularBeforeFirst(t *testing.T) {
	input := "1\n000000000000000200000000000000030009"
	got, err := FlacSeekAnchor(input)
	if err != nil {
		t.Fatalf("before first: %v", err)
	}
	const expected = "start"
	if got != expected {
		t.Errorf("before first: got %q; want %q", got, expected)
	}
}

func TestRegularShortHeader(t *testing.T) {
	input := "9\n01"
	got, err := FlacSeekAnchor(input)
	if err == nil {
		t.Fatalf("invalid short header: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
