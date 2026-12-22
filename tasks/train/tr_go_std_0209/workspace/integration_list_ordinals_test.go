package listordinals

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestListOrdinalsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"explicit zero", "{\"Reversed\":false,\"Start\":0,\"Items\":[{},{}]}", "0 1"}, {"override reversed", "{\"Reversed\":true,\"Start\":null,\"Items\":[{},{\"Value\":-1},{}]}", "3 -1 -2"}, {"child not counted", "{\"Reversed\":true,\"Start\":null,\"Items\":[{\"Child\":{\"Reversed\":false,\"Start\":null,\"Items\":[{},{}]}},{}]}", "2 2.1 2.2 1"}, {"empty", "{\"Reversed\":true,\"Start\":null,\"Items\":[]}", ""}, {"negative reset", "{\"Reversed\":false,\"Start\":-1,\"Items\":[{},{\"Value\":0},{}]}", "-1 0 1"}, {"absolute reset of inner counter", "{\"Reversed\":false,\"Items\":[{\"Value\":9,\"Child\":{\"Reversed\":false,\"Items\":[{\"Value\":-2},{}]}},{}]}", "9 9.-2 9.-1 10"}, {"child must not change outer sibling", "{\"Reversed\":true,\"Items\":[{\"Child\":{\"Start\":80,\"Items\":[{},{}]}},{}]}", "2 2.80 2.81 1"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := ListOrdinals(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := ListOrdinals("{\"Reversed\":true,\"Start\":null,\"Items\":[{\"Value\":2000000}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := ListOrdinals(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
