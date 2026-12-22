package stablefordround

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestStablefordRoundAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"rank not order", "{\"Handicap\":1,\"Holes\":[{\"Par\":4,\"Index\":2,\"Gross\":4},{\"Par\":4,\"Index\":1,\"Gross\":4}]}", "2,3:5"}, {"pickup", "{\"Handicap\":3,\"Holes\":[{\"Par\":4,\"Index\":1,\"Gross\":0}]}", "0:0"}, {"multiple circuits", "{\"Handicap\":5,\"Holes\":[{\"Par\":3,\"Index\":2,\"Gross\":5},{\"Par\":3,\"Index\":1,\"Gross\":5}]}", "2,3:5"}, {"floor", "{\"Handicap\":0,\"Holes\":[{\"Par\":5,\"Index\":1,\"Gross\":10}]}", "0:0"}, {"spare strokes in course index order", "{\"Handicap\":5,\"Holes\":[{\"Par\":4,\"Index\":3,\"Gross\":7},{\"Par\":3,\"Index\":1,\"Gross\":7},{\"Par\":5,\"Index\":4,\"Gross\":0},{\"Par\":3,\"Index\":2,\"Gross\":2}]}", "0,0,0,4:4"}, {"no allowance multiple eagles", "{\"Handicap\":0,\"Holes\":[{\"Par\":5,\"Index\":1,\"Gross\":3},{\"Par\":5,\"Index\":2,\"Gross\":3}]}", "4,4:8"}, {"picked up despite allowance of several strokes", "{\"Handicap\":11,\"Holes\":[{\"Par\":4,\"Index\":2,\"Gross\":0},{\"Par\":5,\"Index\":1,\"Gross\":6}]}", "0,7:7"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := StablefordRound(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := StablefordRound("{\"Handicap\":1,\"Holes\":[{\"Par\":4,\"Index\":1,\"Gross\":4},{\"Par\":4,\"Index\":1,\"Gross\":3}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := StablefordRound(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
