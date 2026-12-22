package stretchlanes

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestStretchLanesAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"no marks", "{\"Samples\":\"...\",\"Target\":2}", "1,2"}, {"split bands", "{\"Samples\":\"#.##\",\"Target\":6}", "0,1,2,2,3,3"}, {"fixed only fits", "{\"Samples\":\".##.\",\"Target\":2}", "0,3"}, {"one stretch", "{\"Samples\":\".#.\",\"Target\":5}", "0,1,1,1,2"}, {"no target pixels when all positions stretch", "{\"Samples\":\"..\",\"Target\":0}", ""}, {"land on fixed center", "{\"Samples\":\"##.##\",\"Target\":3}", "1,2,4"}, {"uneven allocation at both ends", "{\"Samples\":\"###..#\",\"Target\":9}", "0,1,1,2,2,3,4,5,5"}, {"one pixel allocated after protected borders", "{\"Samples\":\".#.#.\",\"Target\":4}", "0,2,3,4"}, {"target exactly natural width", "{\"Samples\":\".##.#\",\"Target\":5}", "0,1,2,3,4"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := StretchLanes(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := StretchLanes("{\"Samples\":\"..#\",\"Target\":1}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := StretchLanes(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
