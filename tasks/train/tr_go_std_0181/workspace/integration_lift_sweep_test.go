package liftsweep

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestLiftSweepAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"default sweep", "{\"Start\":5,\"Direction\":\"\",\"Cab\":[3,7],\"Hall\":[]}", "7 3"}, {"opposite ahead", "{\"Start\":3,\"Direction\":\"UP\",\"Cab\":[1],\"Hall\":[[7,-1]]}", "7 1"}, {"same floor two directions", "{\"Start\":2,\"Direction\":\"UP\",\"Cab\":[4],\"Hall\":[[2,-1],[2,1]]}", "2 4 2"}, {"idle", "{\"Start\":0,\"Direction\":\"DOWN\",\"Cab\":[],\"Hall\":[]}", ""}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := LiftSweep(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := LiftSweep("{\"Start\":2,\"Direction\":\"UP\",\"Cab\":[],\"Hall\":[[4,0]]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := LiftSweep(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
