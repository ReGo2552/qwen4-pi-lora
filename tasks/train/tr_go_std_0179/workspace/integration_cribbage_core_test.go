package cribbagecore

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestCribbageCoreAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"double run", "2 3 3 4 5", "fifteens=2 pairs=2 runs=8"}, {"ten alias", "9 10 J Q K", "fifteens=0 pairs=0 runs=5"}, {"fifteens", "5 5 5 5 K", "fifteens=16 pairs=12 runs=0"}, {"no points", "A 3 7 9 K", "fifteens=0 pairs=0 runs=0"}, {"four fives one ten and four triples", "5 5 5 5 T", "fifteens=16 pairs=12 runs=0"}, {"run multiplicity formed by two doubled ends", "4 4 5 6 6", "fifteens=8 pairs=4 runs=12"}, {"face values do not erase rank distances", "9 T j q k", "fifteens=0 pairs=0 runs=5"}, {"ace cannot wrap from king to two", "Q K A 2 4", "fifteens=4 pairs=0 runs=0"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := CribbageCore(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := CribbageCore("2 2 2 2 2")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := CribbageCore(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
