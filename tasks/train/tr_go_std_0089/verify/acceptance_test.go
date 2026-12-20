package nonogramconsensus

import (
	"testing"
)

func TestExtraPinnedEnd(t *testing.T) {
	input := ".#??;2"
	got, err := NonogramConsensus(input)
	if err != nil {
		t.Fatalf("pinned end: %v", err)
	}
	const expected = ".##."
	if got != expected {
		t.Errorf("pinned end: got %q; want %q", got, expected)
	}
}

func TestExtraForbiddenMiddle(t *testing.T) {
	input := "#.#;3"
	got, err := NonogramConsensus(input)
	if err == nil {
		t.Fatalf("invalid forbidden middle: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNoRoom(t *testing.T) {
	input := "???;2,1"
	got, err := NonogramConsensus(input)
	if err == nil {
		t.Fatalf("invalid no room: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraTwoEndpoints(t *testing.T) {
	input := "#???.;1,1"
	got, err := NonogramConsensus(input)
	if err != nil {
		t.Fatalf("two endpoints: %v", err)
	}
	const expected = "#.??."
	if got != expected {
		t.Errorf("two endpoints: got %q; want %q", got, expected)
	}
}
