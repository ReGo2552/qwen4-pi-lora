package contourfillprobe

import (
	"testing"
)

func TestRegularCutout(t *testing.T) {
	input := "MOVE -4 -4\nLINE 4 -4\nLINE 4 4\nLINE -4 4\nCLOSE\nMOVE -1 -1\nLINE 1 -1\nLINE 1 1\nLINE -1 1\nCLOSE\nTEST 0 0\nTEST 2 0\nTEST -1 0"
	got, err := ContourFillProbe(input)
	if err != nil {
		t.Fatalf("cutout: %v", err)
	}
	const expected = "out in edge"
	if got != expected {
		t.Errorf("cutout: got %q; want %q", got, expected)
	}
}

func TestRegularEmptySheet(t *testing.T) {
	input := "TEST 3 4"
	got, err := ContourFillProbe(input)
	if err != nil {
		t.Fatalf("empty sheet: %v", err)
	}
	const expected = "out"
	if got != expected {
		t.Errorf("empty sheet: got %q; want %q", got, expected)
	}
}

func TestRegularLeftWall(t *testing.T) {
	input := "MOVE 0 0\nLINE 6 0\nLINE 6 4\nLINE 0 4\nCLOSE\nTEST 0 3"
	got, err := ContourFillProbe(input)
	if err != nil {
		t.Fatalf("left wall: %v", err)
	}
	const expected = "edge"
	if got != expected {
		t.Errorf("left wall: got %q; want %q", got, expected)
	}
}

func TestRegularUnfinished(t *testing.T) {
	input := "MOVE 0 0\nLINE 1 1"
	got, err := ContourFillProbe(input)
	if err == nil {
		t.Fatalf("invalid unfinished: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularSlantEdge(t *testing.T) {
	input := "MOVE 0 0\nLINE 6 6\nLINE 0 6\nCLOSE\nTEST 3 3"
	got, err := ContourFillProbe(input)
	if err != nil {
		t.Fatalf("slant edge: %v", err)
	}
	const expected = "edge"
	if got != expected {
		t.Errorf("slant edge: got %q; want %q", got, expected)
	}
}
