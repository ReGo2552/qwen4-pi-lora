package icyinterleave

import (
	"testing"
)

func TestExtraTwoBlocks(t *testing.T) {
	input := "1\n6100620153747265616d5469746c653d2754273b"
	got, err := IcyInterleave(input)
	if err != nil {
		t.Fatalf("two blocks: %v", err)
	}
	const expected = "2=T"
	if got != expected {
		t.Errorf("two blocks: got %q; want %q", got, expected)
	}
}

func TestExtraUnrelatedTag(t *testing.T) {
	input := "2\n636401436f6c6f723d2767726579273b000000"
	got, err := IcyInterleave(input)
	if err != nil {
		t.Fatalf("unrelated tag: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("unrelated tag: got %q; want %q", got, expected)
	}
}

func TestExtraShortMeta(t *testing.T) {
	input := "1\n000201"
	got, err := IcyInterleave(input)
	if err == nil {
		t.Fatalf("invalid short meta: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraLeftoverAudio(t *testing.T) {
	input := "5\n0102"
	got, err := IcyInterleave(input)
	if err != nil {
		t.Fatalf("leftover audio: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("leftover audio: got %q; want %q", got, expected)
	}
}

func TestExtraNoAudioBytes(t *testing.T) {
	input := "3\n"
	got, err := IcyInterleave(input)
	if err != nil {
		t.Fatalf("no audio bytes: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no audio bytes: got %q; want %q", got, expected)
	}
}
