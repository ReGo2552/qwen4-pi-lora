package ogglacebook

import (
	"testing"
)

func TestRegularContinuationWithEos(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAABwAAAAAAAAAB/2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ09nZ1MABQAAAAAAAAAAWwAAAAgAAAAAAAAAAgEDZ2dnZw=="
	got, err := OggLaceBook(input)
	if err != nil {
		t.Fatalf("continuation with eos: %v", err)
	}
	const expected = "256,3"
	if got != expected {
		t.Errorf("continuation with eos: got %q; want %q", got, expected)
	}
}

func TestRegularMultipleComplete(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAAAQAAAAAAAAADAgAEZ2dnZ2dn"
	got, err := OggLaceBook(input)
	if err != nil {
		t.Fatalf("multiple complete: %v", err)
	}
	const expected = "2,0,4"
	if got != expected {
		t.Errorf("multiple complete: got %q; want %q", got, expected)
	}
}

func TestRegularPacketUnclosed(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAAAgAAAAAAAAAB/2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZ2dnZw=="
	got, err := OggLaceBook(input)
	if err == nil {
		t.Fatalf("invalid packet unclosed: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularNoSegments(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAAAgAAAAAAAAAA"
	got, err := OggLaceBook(input)
	if err != nil {
		t.Fatalf("no segments: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no segments: got %q; want %q", got, expected)
	}
}
