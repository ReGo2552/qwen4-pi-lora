package hlsslicemanifest

import (
	"testing"
)

func TestRegularImplicitSequence(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:4@0\na\n#EXT-X-BYTERANGE:2\na"
	got, err := HlsSliceManifest(input)
	if err != nil {
		t.Fatalf("implicit sequence: %v", err)
	}
	const expected = "a 0:4\na 4:6"
	if got != expected {
		t.Errorf("implicit sequence: got %q; want %q", got, expected)
	}
}

func TestRegularWholeBreaksRange(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:3@9\na\na\n#EXT-X-BYTERANGE:2\na"
	got, err := HlsSliceManifest(input)
	if err == nil {
		t.Fatalf("invalid whole breaks range: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularSimpleList(t *testing.T) {
	input := "#EXTM3U\na\n# comment\nb"
	got, err := HlsSliceManifest(input)
	if err != nil {
		t.Fatalf("simple list: %v", err)
	}
	const expected = "a all\nb all"
	if got != expected {
		t.Errorf("simple list: got %q; want %q", got, expected)
	}
}

func TestRegularDangling(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:8"
	got, err := HlsSliceManifest(input)
	if err == nil {
		t.Fatalf("invalid dangling: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
