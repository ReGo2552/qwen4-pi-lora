package nonogramconsensus

import (
	"testing"
)

func TestRegularCentralForcedBlock(t *testing.T) {
	input := "?????;3"
	got, err := NonogramConsensus(input)
	if err != nil {
		t.Fatalf("central forced block: %v", err)
	}
	const expected = "??#??"
	if got != expected {
		t.Errorf("central forced block: got %q; want %q", got, expected)
	}
}

func TestRegularSeparatorRequired(t *testing.T) {
	input := "???;1,1"
	got, err := NonogramConsensus(input)
	if err != nil {
		t.Fatalf("separator required: %v", err)
	}
	const expected = "#.#"
	if got != expected {
		t.Errorf("separator required: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyClue(t *testing.T) {
	input := "???;-"
	got, err := NonogramConsensus(input)
	if err != nil {
		t.Fatalf("empty clue: %v", err)
	}
	const expected = "..."
	if got != expected {
		t.Errorf("empty clue: got %q; want %q", got, expected)
	}
}

func TestRegularImpossible(t *testing.T) {
	input := "##;1"
	got, err := NonogramConsensus(input)
	if err == nil {
		t.Fatalf("invalid impossible: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
