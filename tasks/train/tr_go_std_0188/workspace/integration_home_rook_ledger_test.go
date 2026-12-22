package homerookledger

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestHomeRookLedgerAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"capital file", "QK\nR A1 A3 -", "K"}, {"opposing rook captured", "KQkq\nR a1 a8 r", "Kk"}, {"moving a king", "KQkq\nk e8 d7 -", "KQ"}, {"not restored", "K\nR h1 h5 -\nR h5 h1 -", "- -"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := HomeRookLedger(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := HomeRookLedger("K\nR a0 h8 -")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := HomeRookLedger(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
