package droplabels

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestDropLabelsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"ten minute point", "D 00:10:00;00", "17982"}, {"first drop", "E 1800", "00:01:00;02"}, {"near hour", "D 01:00:00;00\nE 107892", "107892\n01:00:00;00"}, {"zero", "D 00:00:00;00", "0"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := DropLabels(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := DropLabels("D 00:01:00;01")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := DropLabels(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
