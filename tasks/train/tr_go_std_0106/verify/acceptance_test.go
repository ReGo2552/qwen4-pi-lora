package contourfillprobe

import (
	"testing"
)

func TestExtraBoundaryPriority(t *testing.T) {
	input := "MOVE 0 0\nLINE 6 0\nLINE 6 4\nLINE 0 4\nCLOSE\nTEST 0 3"
	got, err := ContourFillProbe(input)
	if err != nil {
		t.Fatalf("boundary priority: %v", err)
	}
	const expected = "edge"
	if got != expected {
		t.Errorf("boundary priority: got %q; want %q", got, expected)
	}
}

func TestExtraAboveVertex(t *testing.T) {
	input := "MOVE 0 0\nLINE 4 0\nLINE 2 4\nCLOSE\nTEST 9 4"
	got, err := ContourFillProbe(input)
	if err != nil {
		t.Fatalf("above vertex: %v", err)
	}
	const expected = "out"
	if got != expected {
		t.Errorf("above vertex: got %q; want %q", got, expected)
	}
}

func TestExtraLineTooEarly(t *testing.T) {
	input := "LINE 0 0"
	got, err := ContourFillProbe(input)
	if err == nil {
		t.Fatalf("invalid line too early: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraCloseTwice(t *testing.T) {
	input := "CLOSE"
	got, err := ContourFillProbe(input)
	if err == nil {
		t.Fatalf("invalid close twice: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
