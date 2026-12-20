package hlsslicemanifest

import (
	"testing"
)

func TestExtraDifferentResources(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:3@5\na\n#EXT-X-BYTERANGE:1\nb"
	got, err := HlsSliceManifest(input)
	if err == nil {
		t.Fatalf("invalid different resources: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOffsetReset(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:4@3\nx\n#EXT-X-BYTERANGE:1@1\nx"
	got, err := HlsSliceManifest(input)
	if err != nil {
		t.Fatalf("offset reset: %v", err)
	}
	const expected = "x 3:7\nx 1:2"
	if got != expected {
		t.Errorf("offset reset: got %q; want %q", got, expected)
	}
}

func TestExtraOverflow(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:1@9223372036854775807\nz"
	got, err := HlsSliceManifest(input)
	if err == nil {
		t.Fatalf("invalid overflow: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraDuplicate(t *testing.T) {
	input := "#EXTM3U\n#EXT-X-BYTERANGE:1@2\n#EXT-X-BYTERANGE:2@3\na"
	got, err := HlsSliceManifest(input)
	if err == nil {
		t.Fatalf("invalid duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
