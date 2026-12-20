package flacseekanchor

import (
	"testing"
)

func TestExtraIgnorePlaceholder(t *testing.T) {
	input := "7\nffffffffffffffff00000000000000000000000000000000000200000000000000220009"
	got, err := FlacSeekAnchor(input)
	if err != nil {
		t.Fatalf("ignore placeholder: %v", err)
	}
	const expected = "2@34+9"
	if got != expected {
		t.Errorf("ignore placeholder: got %q; want %q", got, expected)
	}
}

func TestExtraDuplicateSample(t *testing.T) {
	input := "42\n000000000000000300000000000000050007000000000000000300000000000000050007"
	got, err := FlacSeekAnchor(input)
	if err == nil {
		t.Fatalf("invalid duplicate sample: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraZeroFrameCount(t *testing.T) {
	input := "9\n000000000000000300000000000000040000"
	got, err := FlacSeekAnchor(input)
	if err == nil {
		t.Fatalf("invalid zero frame count: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
