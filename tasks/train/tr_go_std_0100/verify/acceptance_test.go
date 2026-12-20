package ogglacebook

import (
	"testing"
)

func TestExtraSequenceWrap(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAA/////wAAAAABAWdPZ2dTAAAAAAAAAAAAAFsAAAAAAAAAAAAAAAEA"
	got, err := OggLaceBook(input)
	if err != nil {
		t.Fatalf("sequence wrap: %v", err)
	}
	const expected = "1,0"
	if got != expected {
		t.Errorf("sequence wrap: got %q; want %q", got, expected)
	}
}

func TestExtraSerialChange(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAAAQAAAAAAAAABB2dnZ2dnZ2dPZ2dTAAAAAAAAAAAAAAIAAAACAAAAAAAAAAECZ2c="
	got, err := OggLaceBook(input)
	if err == nil {
		t.Fatalf("invalid serial change: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraFalseContinuation(t *testing.T) {
	input := "T2dnUwABAAAAAAAAAABbAAAAAQAAAAAAAAABBGdnZ2c="
	got, err := OggLaceBook(input)
	if err == nil {
		t.Fatalf("invalid false continuation: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBodyCutoff(t *testing.T) {
	input := "T2dnUwAAAAAAAAAAAABbAAAAAAAAAAAAAAABBGdnZw=="
	got, err := OggLaceBook(input)
	if err == nil {
		t.Fatalf("invalid body cutoff: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
