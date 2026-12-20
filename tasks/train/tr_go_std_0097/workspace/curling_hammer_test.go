package curlinghammer

import (
	"testing"
)

func TestRegularButtonTie(t *testing.T) {
	input := "hammer Y\nR:4 Y:4 Y:12"
	got, err := CurlingHammer(input)
	if err != nil {
		t.Fatalf("button tie: %v", err)
	}
	const expected = "0:0 hammer=Y"
	if got != expected {
		t.Errorf("button tie: got %q; want %q", got, expected)
	}
}

func TestRegularEdgeScores(t *testing.T) {
	input := "hammer Y\nY:100 R:101"
	got, err := CurlingHammer(input)
	if err != nil {
		t.Fatalf("edge scores: %v", err)
	}
	const expected = "0:1 hammer=R"
	if got != expected {
		t.Errorf("edge scores: got %q; want %q", got, expected)
	}
}

func TestRegularMultipleEnds(t *testing.T) {
	input := "hammer R\nR:5 R:9 Y:11\n-\nY:1 R:2"
	got, err := CurlingHammer(input)
	if err != nil {
		t.Fatalf("multiple ends: %v", err)
	}
	const expected = "2:1 hammer=R"
	if got != expected {
		t.Errorf("multiple ends: got %q; want %q", got, expected)
	}
}

func TestRegularInvalidRock(t *testing.T) {
	input := "hammer R\nB:12"
	got, err := CurlingHammer(input)
	if err == nil {
		t.Fatalf("invalid invalid rock: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
