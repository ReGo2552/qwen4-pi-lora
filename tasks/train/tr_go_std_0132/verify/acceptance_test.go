package pcmenvelope

import (
	"testing"
)

func TestExtraPositiveMax(t *testing.T) {
	input := "3|ffff7f"
	got, err := Pcm24Envelope(input)
	if err != nil {
		t.Fatalf("positive max: %v", err)
	}
	const expected = "8388607"
	if got != expected {
		t.Errorf("positive max: got %q; want %q", got, expected)
	}
}

func TestExtraSignedLowBit(t *testing.T) {
	input := "1|010080"
	got, err := Pcm24Envelope(input)
	if err != nil {
		t.Fatalf("signed low bit: %v", err)
	}
	const expected = "8388607"
	if got != expected {
		t.Errorf("signed low bit: got %q; want %q", got, expected)
	}
}

func TestExtraNothing(t *testing.T) {
	input := "1|"
	got, err := Pcm24Envelope(input)
	if err != nil {
		t.Fatalf("nothing: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("nothing: got %q; want %q", got, expected)
	}
}

func TestExtraBadWindow(t *testing.T) {
	input := "0|"
	got, err := Pcm24Envelope(input)
	if err == nil {
		t.Fatalf("invalid bad window: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
