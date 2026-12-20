package ptsunwrapper

import (
	"testing"
)

func TestRegularPresentationReorder(t *testing.T) {
	input := "START 4\nSTAMP 14\nSTAMP 1\nSTAMP 0\nSTAMP 2"
	got, err := PtsUnwrapper(input)
	if err != nil {
		t.Fatalf("presentation reorder: %v", err)
	}
	const expected = "14 17 16 18"
	if got != expected {
		t.Errorf("presentation reorder: got %q; want %q", got, expected)
	}
}

func TestRegularWideCounter(t *testing.T) {
	input := "START 40\nSTAMP 1099511627775\nSTAMP 0"
	got, err := PtsUnwrapper(input)
	if err != nil {
		t.Fatalf("wide counter: %v", err)
	}
	const expected = "1099511627775 1099511627776"
	if got != expected {
		t.Errorf("wide counter: got %q; want %q", got, expected)
	}
}

func TestRegularAmbiguousHop(t *testing.T) {
	input := "START 4\nSTAMP 2\nSTAMP 10"
	got, err := PtsUnwrapper(input)
	if err == nil {
		t.Fatalf("invalid ambiguous hop: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularBreakTimeline(t *testing.T) {
	input := "START 4\nSTAMP 15\nRESET\nSTAMP 1"
	got, err := PtsUnwrapper(input)
	if err != nil {
		t.Fatalf("break timeline: %v", err)
	}
	const expected = "15 1"
	if got != expected {
		t.Errorf("break timeline: got %q; want %q", got, expected)
	}
}
