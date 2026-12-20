package fractionalaudioblocks

import (
	"testing"
)

func TestRegularShiftedStart(t *testing.T) {
	input := "5 2 1 1 3"
	got, err := FractionalAudioBlocks(input)
	if err != nil {
		t.Fatalf("shifted start: %v", err)
	}
	const expected = "3,2,3"
	if got != expected {
		t.Errorf("shifted start: got %q; want %q", got, expected)
	}
}

func TestRegularNtscCadence(t *testing.T) {
	input := "48000 30000 1001 0 5"
	got, err := FractionalAudioBlocks(input)
	if err != nil {
		t.Fatalf("ntsc cadence: %v", err)
	}
	const expected = "1601,1602,1601,1602,1602"
	if got != expected {
		t.Errorf("ntsc cadence: got %q; want %q", got, expected)
	}
}

func TestRegularEmpty(t *testing.T) {
	input := "1 5 1 7 0"
	got, err := FractionalAudioBlocks(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}
