package ptsunwrapper

import (
	"testing"
)

func TestExtraNegativeTimeline(t *testing.T) {
	input := "START 3\nSTAMP 0\nSTAMP 7\nSTAMP 6"
	got, err := PtsUnwrapper(input)
	if err != nil {
		t.Fatalf("negative timeline: %v", err)
	}
	const expected = "0 -1 -2"
	if got != expected {
		t.Errorf("negative timeline: got %q; want %q", got, expected)
	}
}

func TestExtraNoSamples(t *testing.T) {
	input := "START 16\nRESET"
	got, err := PtsUnwrapper(input)
	if err != nil {
		t.Fatalf("no samples: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no samples: got %q; want %q", got, expected)
	}
}

func TestExtraTooLarge(t *testing.T) {
	input := "START 6\nSTAMP 64"
	got, err := PtsUnwrapper(input)
	if err == nil {
		t.Fatalf("invalid too large: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraReconfiguration(t *testing.T) {
	input := "START 4\nSTART 6"
	got, err := PtsUnwrapper(input)
	if err == nil {
		t.Fatalf("invalid reconfiguration: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
