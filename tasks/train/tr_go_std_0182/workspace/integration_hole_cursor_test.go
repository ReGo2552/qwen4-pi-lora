package holecursor

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestHoleCursorAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"punch length", "{\"Size\":8,\"Ops\":[\"W 0 8\",\"P 3 2\",\"H 0\",\"D 3\"]}", "3,5"}, {"virtual hole", "{\"Size\":4,\"Ops\":[\"W 1 4\",\"H 1\",\"D 4\",\"H 4\"]}", "4,-,-"}, {"empty and gap", "{\"Size\":5,\"Ops\":[\"D 0\",\"H 0\",\"W 3 1\",\"D 1\"]}", "-,0,3"}, {"zero file", "{\"Size\":0,\"Ops\":[\"H 0\",\"D 0\"]}", "-,-"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := HoleCursor(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := HoleCursor("{\"Size\":4,\"Ops\":[\"P 0 -2\"]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := HoleCursor(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
