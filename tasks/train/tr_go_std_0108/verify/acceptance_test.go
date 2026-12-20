package hotmirrorextent

import (
	"testing"
)

func TestExtraAdjacentMappingsMerge(t *testing.T) {
	input := "VOL 4\nMAP 0 2 d 5 1\nMAP 2 2 d 7 9\nREAD 1 3"
	got, err := HotMirrorExtent(input)
	if err != nil {
		t.Fatalf("adjacent mappings merge: %v", err)
	}
	const expected = "d@6+3"
	if got != expected {
		t.Errorf("adjacent mappings merge: got %q; want %q", got, expected)
	}
}

func TestExtraDisconnectedOffsets(t *testing.T) {
	input := "VOL 4\nMAP 0 4 d 7 8\nMAP 1 1 d 10 1\nREAD 0 3"
	got, err := HotMirrorExtent(input)
	if err != nil {
		t.Fatalf("disconnected offsets: %v", err)
	}
	const expected = "d@7+1 d@10+1 d@9+1"
	if got != expected {
		t.Errorf("disconnected offsets: got %q; want %q", got, expected)
	}
}

func TestExtraSecondVolume(t *testing.T) {
	input := "VOL 1\nVOL 2"
	got, err := HotMirrorExtent(input)
	if err == nil {
		t.Fatalf("invalid second volume: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNoHeader(t *testing.T) {
	input := "READ 0 1"
	got, err := HotMirrorExtent(input)
	if err == nil {
		t.Fatalf("invalid no header: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
