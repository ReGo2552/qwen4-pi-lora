package doubleoutvisit

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestDoubleOutVisitAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"bull checkout", "50\nDB", "0"}, {"rollback whole visit", "40\nS5 T12 MISS\nD20", "40,0"}, {"ordinary visit", "80\nT20 S4\nD8", "16,0"}, {"single bull", "60\nSB MISS", "35"}, {"bust then two dart checkout", "64\nT20 S3\nD16 D16", "64,0"}, {"bull overshoot after scoring", "47\nT7 DB\nS7 D20", "47,0"}, {"three misses consume visit but no score", "51\nMISS MISS MISS\nS1 DB", "51,0"}, {"valid remainder after win ignored", "12\nD6 T20 SB", "0"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := DoubleOutVisit(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := DoubleOutVisit("20\nD1 Z20")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := DoubleOutVisit(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
