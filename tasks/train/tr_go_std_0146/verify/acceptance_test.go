package fractionalaudioblocks

import (
	"testing"
)

func TestExtraLargeIndex(t *testing.T) {
	input := "5 2 1 999999999999999999 2"
	got, err := FractionalAudioBlocks(input)
	if err != nil {
		t.Fatalf("large index: %v", err)
	}
	const expected = "3,2"
	if got != expected {
		t.Errorf("large index: got %q; want %q", got, expected)
	}
}

func TestExtraZeroDenominator(t *testing.T) {
	input := "4 2 0 1 1"
	got, err := FractionalAudioBlocks(input)
	if err == nil {
		t.Fatalf("invalid zero denominator: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraSilentFrames(t *testing.T) {
	input := "1 4 1 2 3"
	got, err := FractionalAudioBlocks(input)
	if err != nil {
		t.Fatalf("silent frames: %v", err)
	}
	const expected = "0,1,0"
	if got != expected {
		t.Errorf("silent frames: got %q; want %q", got, expected)
	}
}
