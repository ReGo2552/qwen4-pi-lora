package hotmirrorextent

import (
	"testing"
)

func TestRegularReadSparseBackfill(t *testing.T) {
	input := "VOL 6\nMAP 2 2 b 0 3\nREAD 0 6"
	got, err := HotMirrorExtent(input)
	if err != nil {
		t.Fatalf("read sparse backfill: %v", err)
	}
	const expected = "-+2 b@0+2 -+2"
	if got != expected {
		t.Errorf("read sparse backfill: got %q; want %q", got, expected)
	}
}

func TestRegularEqualPriorityOverlay(t *testing.T) {
	input := "VOL 3\nMAP 0 3 a 10 1\nMAP 1 1 b 3 1\nREAD 0 3"
	got, err := HotMirrorExtent(input)
	if err != nil {
		t.Fatalf("equal priority overlay: %v", err)
	}
	const expected = "a@10+1 b@3+1 a@12+1"
	if got != expected {
		t.Errorf("equal priority overlay: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyDisk(t *testing.T) {
	input := "VOL 2\nREAD 0 2"
	got, err := HotMirrorExtent(input)
	if err != nil {
		t.Fatalf("empty disk: %v", err)
	}
	const expected = "-+2"
	if got != expected {
		t.Errorf("empty disk: got %q; want %q", got, expected)
	}
}

func TestRegularOutside(t *testing.T) {
	input := "VOL 2\nREAD 1 2"
	got, err := HotMirrorExtent(input)
	if err == nil {
		t.Fatalf("invalid outside: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
